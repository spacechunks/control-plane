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

package v1alpha1

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"uuid"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	apierr "github.com/spacechunks/control-plane/internal/error"
	"github.com/spacechunks/control-plane/internal/ptr"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
	"github.com/spacechunks/control-plane/internal/service/server/image"
)

func (s Handler) ListImages(
	ctx context.Context,
	req serverv1alpha1.ListImagesRequestObject,
) (serverv1alpha1.ListImagesResponseObject, error) {
	imgs, err := s.imageService.ListImages(ctx)
	if err != nil {
		return nil, err
	}

	ret := make([]serverv1alpha1.Image, 0, len(imgs))
	for _, i := range imgs {
		ret = append(ret, codec.ImageToTransport(i))
	}

	return serverv1alpha1.ListImages200JSONResponse{
		Images: ret,
	}, nil
}

func (s Handler) CreateImage(
	ctx context.Context,
	req serverv1alpha1.CreateImageRequestObject,
) (serverv1alpha1.CreateImageResponseObject, error) {
	args := image.CreateImageArgs{
		Name:   req.Body.Name,
		Labels: ptr.Deref(req.Body.Labels),
	}

	img, err := s.imageService.CreateImage(ctx, args)
	if err != nil {
		return nil, err
	}

	return serverv1alpha1.CreateImage200JSONResponse{
		Image: codec.ImageToTransport(img),
	}, nil
}

func (s Handler) DeleteImage(
	ctx context.Context,
	req serverv1alpha1.DeleteImageRequestObject,
) (serverv1alpha1.DeleteImageResponseObject, error) {
	img, err := s.imageService.DeleteImage(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("delete image: %w", err)
	}

	return serverv1alpha1.DeleteImage202JSONResponse{
		Job: serverv1alpha1.Job{
			Id:         uuid.NewV7().String(),
			ResourceId: img.ID,
			State:      serverv1alpha1.JobStateRunning,
		},
	}, nil
}

func (s Handler) GetImage(
	ctx context.Context,
	req serverv1alpha1.GetImageRequestObject,
) (serverv1alpha1.GetImageResponseObject, error) {
	img, err := s.imageService.ImageByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return serverv1alpha1.GetImage200JSONResponse{
		Image: codec.ImageToTransport(img),
	}, nil
}

func (s Handler) UploadImage(
	ctx context.Context,
	req serverv1alpha1.UploadImageRequestObject,
) (serverv1alpha1.UploadImageResponseObject, error) {
	img, err := s.imageService.ImageByID(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("by id: %w", err)
	}

	part, err := nextFilePart(req)
	if err != nil {
		return nil, err
	}

	defer part.Close()

	if err := s.imageService.SaveImage(ctx, img.ID, part); err != nil {
		if m, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, apierr.BadRequest(
				fmt.Sprintf("upload size exceeded. uploads can only be %d bytes at max", m.Limit),
			)
		}
		return nil, fmt.Errorf("save: %w", err)
	}

	return serverv1alpha1.UploadImage202JSONResponse{
		Job: serverv1alpha1.Job{
			Id:         uuid.NewV7().String(),
			ResourceId: img.ID,
			State:      serverv1alpha1.JobStateRunning,
		},
	}, nil
}

func nextFilePart(req serverv1alpha1.UploadImageRequestObject) (*multipart.Part, error) {
	for {
		part, err := req.Body.NextPart()
		if err == io.EOF {
			return nil, image.ErrFileFieldMissing
		}

		if err != nil {
			return nil, fmt.Errorf("next part: %w", err)
		}

		if part.FormName() != "file" || part.FileName() == "" {
			part.Close()
			continue
		}

		return part, nil
	}
}
