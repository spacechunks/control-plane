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
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/oras-project/oras-go/v3/errdef"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/job"
)

type DeleteImageWorker struct {
	river.WorkerDefaults[job.DeleteImage]
	logger   *slog.Logger
	imgRepo  image.Repository
	registry *remote.Registry
}

func NewDeleteImageWorker(
	logger *slog.Logger,
	imgRepo image.Repository,
	registry *remote.Registry,
) *DeleteImageWorker {
	return &DeleteImageWorker{
		logger:   logger,
		imgRepo:  imgRepo,
		registry: registry,
	}
}

func (w DeleteImageWorker) Work(ctx context.Context, riverJob *river.Job[job.DeleteImage]) error {
	err := w.doWork(ctx, riverJob)
	if err != nil && riverJob.Attempt >= riverJob.MaxAttempts {
		// if job gets canceled because of running into a timeout the ctx will be canceled.
		// reusing ctx and using it to make DB calls will not work. the ctx is already dead
		// and no calls to the db will be made.
		// use a new context derived from ctx that does not share the parent's timeout to avoid this.
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()

		update := image.UpdateImageArgs{
			ID:        riverJob.Args.ImageID,
			State:     new(image.StateError),
			UpdatedAt: time.Now(),
		}

		if _, err := w.imgRepo.UpdateImage(dbCtx, update, nil); err != nil {
			w.logger.ErrorContext(
				ctx,
				"error updating image state",
				"image_id", riverJob.Args.ImageID,
				"err", err,
			)
		}
	}
	return err
}

func (w DeleteImageWorker) doWork(ctx context.Context, riverJob *river.Job[job.DeleteImage]) error {
	id := riverJob.Args.ImageID

	if _, err := w.imgRepo.GetImage(ctx, id); err != nil {
		if errors.Is(err, image.ErrImageNotFound) {
			w.logger.InfoContext(ctx, "image already deleted, nothing to do", "image_id", id)
			return nil
		}
		return fmt.Errorf("get image: %w", err)
	}

	if err := w.cancelPushImageJob(ctx, id); err != nil {
		return fmt.Errorf("cancel push image job: %w", err)
	}

	if err := w.deleteFromRegistry(ctx, id); err != nil {
		return fmt.Errorf("delete from registry: %w", err)
	}

	if _, err := w.imgRepo.DeleteImage(ctx, id); err != nil && !errors.Is(err, image.ErrImageNotFound) {
		return fmt.Errorf("delete image: %w", err)
	}

	w.logger.InfoContext(ctx, "image deleted", "image_id", id)

	return nil
}

func (w DeleteImageWorker) cancelPushImageJob(ctx context.Context, imageID string) error {
	client := river.ClientFromContext[pgx.Tx](ctx)

	filter, err := json.Marshal(map[string]string{"image_id": imageID})
	if err != nil {
		return fmt.Errorf("marshal filter: %w", err)
	}

	res, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(job.PushImage{}.Kind()).
		States(
			rivertype.JobStateAvailable,
			rivertype.JobStateRunning,
			rivertype.JobStateRetryable,
			rivertype.JobStateScheduled,
			rivertype.JobStatePending,
		).
		Where("args @> @image_id::jsonb", river.NamedArgs{"image_id": string(filter)}),
	)
	if err != nil {
		return fmt.Errorf("list jobs: %w", err)
	}

	if len(res.Jobs) == 0 {
		return nil
	}

	w.logger.InfoContext(ctx, "cancelling push image jobs", "image_id", imageID, "count", len(res.Jobs))

	for _, j := range res.Jobs {
		// FIXME: we should probably do this in a transaction, but for now i'm too lazy.
		if _, err := client.JobCancel(ctx, j.ID); err != nil {
			return fmt.Errorf("cancel job: %w", err)
		}
	}

	return nil
}

func (w DeleteImageWorker) deleteFromRegistry(ctx context.Context, id string) error {
	repo, err := w.registry.Repository(ctx, "images/"+id)
	if err != nil {
		return fmt.Errorf("repository: %w", err)
	}

	desc, err := repo.Resolve(ctx, "latest")
	if err != nil {
		if errors.Is(err, errdef.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("resolve: %w", err)
	}

	if err := repo.Delete(ctx, desc); err != nil && !errors.Is(err, errdef.ErrNotFound) {
		return fmt.Errorf("delete: %w", err)
	}

	return nil
}
