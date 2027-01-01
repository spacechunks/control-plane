// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package worker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/klauspost/compress/zstd"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content/oci"
	"github.com/oras-project/oras-go/v3/registry"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/oras-project/oras-go/v3/registry/remote/errcode"
	"github.com/riverqueue/river"
	imagev1 "github.com/spacechunks/image/v1"

	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/job"
)

var (
	errInvalidImage = fmt.Errorf("invalid image")
	errImageGone    = fmt.Errorf("image no longer eligible for push")
)

type PushImageWorker struct {
	river.WorkerDefaults[job.PushImage]
	logger   *slog.Logger
	imgRepo  image.Repository
	s3Client *s3.Client
	s3Bucket string
	registry *remote.Registry
}

func NewPushImageWorker(
	logger *slog.Logger,
	imgRepo image.Repository,
	s3Client *s3.Client,
	s3Bucket string,
	registry *remote.Registry,
) *PushImageWorker {
	return &PushImageWorker{
		logger:   logger,
		imgRepo:  imgRepo,
		s3Client: s3Client,
		s3Bucket: s3Bucket,
		registry: registry,
	}
}

func (w PushImageWorker) Work(ctx context.Context, riverJob *river.Job[job.PushImage]) error {
	var (
		id   = riverJob.Args.ImageID
		args = image.UpdateImageArgs{
			ID:        id,
			State:     new(image.StateError),
			UpdatedAt: time.Now(),
		}
	)

	err := w.doWork(ctx, riverJob)

	if err != nil && errors.Is(err, errImageGone) {
		w.logger.InfoContext(ctx, "image no longer eligible for push, cancelling job", "image_id", id, "err", err)
		return river.JobCancel(err)
	}

	if err != nil && errors.Is(err, errInvalidImage) {
		w.logger.ErrorContext(ctx, "image validation failed", "image_id", id, "err", err)
		// if job gets canceled because of running into a timeout the ctx will be canceled.
		// reusing ctx and using it to make DB calls will not work. the ctx is already dead
		// and no calls to the db will be made.
		// use a new context derived from ctx that does not share the parent's timeout to avoid this.
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()

		if _, err := w.s3Client.DeleteObject(dbCtx, &s3.DeleteObjectInput{
			Bucket: aws.String(w.s3Bucket),
			Key:    aws.String("images/" + id),
		}); err != nil && !isNotFound(err) {
			return fmt.Errorf("delete object: %w", err)
		}

		if _, err := w.imgRepo.UpdateImage(dbCtx, args, nil); err != nil {
			w.logger.ErrorContext(ctx, "error updating image state", "image_id", id, "err", err)
		}
		return river.JobCancel(err)
	}

	if err != nil && riverJob.Attempt >= riverJob.MaxAttempts {
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()

		if _, err := w.imgRepo.UpdateImage(dbCtx, args, nil); err != nil {
			w.logger.ErrorContext(ctx, "error updating image state", "image_id", id, "err", err)
		}
	}

	return err
}

func (w PushImageWorker) doWork(ctx context.Context, riverJob *river.Job[job.PushImage]) error {
	id := riverJob.Args.ImageID

	if _, err := w.imgRepo.GetImage(ctx, id); err != nil {
		if errors.Is(err, image.ErrImageNotFound) {
			return fmt.Errorf("%w: image not found", errImageGone)
		}
		return fmt.Errorf("get image: %w", err)
	}

	dst, err := w.registry.Repository(ctx, "images/"+id)
	if err != nil {
		return fmt.Errorf("repository: %w", err)
	}

	pushed, err := hasTags(ctx, dst)
	if err != nil {
		return fmt.Errorf("check existing tags: %w", err)
	}

	if !pushed {
		w.logger.InfoContext(ctx, "pushing image", "image_id", id)

		if err := w.push(ctx, id, dst); err != nil {
			return fmt.Errorf("push: %w", err)
		}

		w.logger.InfoContext(ctx, "image pushed", "image_id", id)
	}

	if _, err := w.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(w.s3Bucket),
		Key:    aws.String("images/" + id),
	}); err != nil && !isNotFound(err) {
		return fmt.Errorf("delete object: %w", err)
	}

	img, err := w.imgRepo.GetImage(ctx, id)
	if err != nil {
		if errors.Is(err, image.ErrImageNotFound) {
			return fmt.Errorf("%w: image not found", errImageGone)
		}
		return fmt.Errorf("get image: %w", err)
	}

	if img.State == image.StateDeleting {
		return fmt.Errorf("%w: image is being deleted", errImageGone)
	}

	now := time.Now()
	if _, err := w.imgRepo.UpdateImage(ctx, image.UpdateImageArgs{
		ID:        id,
		State:     new(image.StateCreated),
		PushedAt:  &now,
		UpdatedAt: now,
	}, nil); err != nil {
		return fmt.Errorf("update image: %w", err)
	}

	return nil
}

func (w PushImageWorker) Timeout(*river.Job[job.PushImage]) time.Duration {
	return 5 * time.Minute // TODO: configurable
}

func (w PushImageWorker) push(ctx context.Context, id string, dst oras.Target) error {
	tmpDir, err := os.MkdirTemp("", "push-image-*")
	if err != nil {
		return fmt.Errorf("mkdir temp: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	var (
		archivePath = filepath.Join(tmpDir, "image.tar.zst")
		tarPath     = filepath.Join(tmpDir, "image.tar")
	)

	if err := downloadObject(ctx, w.s3Client, w.s3Bucket, "images/"+id, archivePath); err != nil {
		return fmt.Errorf("download object: %w", err)
	}

	if err := verifyArchive(archivePath); err != nil {
		return fmt.Errorf("%w: %w", errInvalidImage, err)
	}

	if err := decompress(archivePath, tarPath); err != nil {
		return fmt.Errorf("decompress: %w", err)
	}

	src, err := oci.NewFromTar(ctx, tarPath)
	if err != nil {
		return fmt.Errorf("open oci store: %w", err)
	}

	// the upload handler already guarantees the layout contains exactly one tagged manifest
	tags, err := registry.Tags(ctx, src)
	if err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	if len(tags) == 0 {
		return fmt.Errorf("no tag found in index.json")
	}
	tag := tags[0]

	if _, err := oras.Copy(ctx, src, tag, dst, "latest", oras.DefaultCopyOptions); err != nil {
		return fmt.Errorf("copy: %w", err)
	}

	return nil
}

func downloadObject(ctx context.Context, s3Client *s3.Client, bucket, key, destPath string) error {
	out, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	defer out.Body.Close()

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, out.Body); err != nil {
		return fmt.Errorf("copy: %w", err)
	}

	return nil
}

func verifyArchive(archivePath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	return imagev1.Verify(f)
}

func decompress(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer in.Close()

	dec, err := zstd.NewReader(in)
	if err != nil {
		return fmt.Errorf("zstd: %w", err)
	}
	defer dec.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer out.Close()

	if _, err := dec.WriteTo(out); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

func isNotFound(err error) bool {
	var respErr *smithyhttp.ResponseError
	return errors.As(err, &respErr) && respErr.HTTPStatusCode() == http.StatusNotFound
}

func hasTags(ctx context.Context, repo registry.TagLister) (bool, error) {
	tags, err := registry.Tags(ctx, repo)
	if err != nil {
		var errResp *errcode.ErrorResponse
		if errors.As(err, &errResp) && errResp.StatusCode == http.StatusNotFound {
			return false, nil
		}
		return false, err
	}

	return len(tags) > 0, nil
}
