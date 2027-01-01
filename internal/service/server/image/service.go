package image

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/job"
)

type CreateImageArgs struct {
	Name   string
	Labels map[string]string
}

type Service interface {
	CreateImage(ctx context.Context, args CreateImageArgs) (Image, error)
	DeleteImage(ctx context.Context, id string) (Image, error)
	ListImages(ctx context.Context) ([]Image, error)
	ImageByID(ctx context.Context, id string) (Image, error)
	SaveImage(ctx context.Context, id string, r io.Reader) error
}

type Backend struct {
	logger   *slog.Logger
	imgRepo  Repository
	s3Client *s3.Client
	s3Bucket string
	q        *queue.RiverClient
}

func NewService(
	logger *slog.Logger,
	imgRepo Repository,
	s3Client *s3.Client,
	s3Bucket string,
	q *queue.RiverClient,
) *Backend {
	return &Backend{
		logger:   logger,
		imgRepo:  imgRepo,
		s3Client: s3Client,
		s3Bucket: s3Bucket,
		q:        q,
	}
}

func (b Backend) CreateImage(ctx context.Context, args CreateImageArgs) (Image, error) {
	createArgs := CreateImageDBArgs{
		ID:        uuid.NewV7().String(),
		Name:      args.Name,
		Labels:    args.Labels,
		State:     StateUploadPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	img, err := b.imgRepo.CreateImage(ctx, createArgs)
	if err != nil {
		return Image{}, fmt.Errorf("create: %w", err)
	}

	return img, nil
}

func (b Backend) DeleteImage(ctx context.Context, id string) (Image, error) {
	servers, err := b.imgRepo.ServersByImage(ctx, id)
	if err != nil {
		return Image{}, fmt.Errorf("servers by image: %w", err)
	}

	if len(servers) > 0 {
		return Image{}, ErrImageInUse
	}

	img, err := b.imgRepo.UpdateImage(ctx, UpdateImageArgs{
		ID:        id,
		State:     new(StateDeleting),
		UpdatedAt: time.Now(),
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "delete_image_v1",
		},
		Args: job.DeleteImage{
			ImageID: id,
		},
		Fn: b.q.InsertJobTX,
	})
	if err != nil {
		return Image{}, fmt.Errorf("update image: %w", err)
	}

	return img, nil
}

func (b Backend) ListImages(ctx context.Context) ([]Image, error) {
	return b.imgRepo.ListImages(ctx)
}

func (b Backend) ImageByID(ctx context.Context, id string) (Image, error) {
	img, err := b.imgRepo.GetImage(ctx, id)
	if err != nil {
		return Image{}, err
	}

	return img, nil
}
