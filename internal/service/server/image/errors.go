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

package image

import (
	"fmt"

	apierr "github.com/spacechunks/control-plane/internal/error"
)

var (
	ErrImageNotFound    = apierr.NotFound("image not found")
	ErrInvalidImageType = apierr.BadRequest("invalid image type")
	ErrTooManyTags      = apierr.BadRequest("oci artifact should contain only one tag")
	ErrArchiveTooLarge  = apierr.BadRequest(
		fmt.Sprintf("decompressed archive larger than %d bytes", int64(maxUncompressed)),
	)
	ErrInvalidImage      = apierr.BadRequest("invalid oci layout: missing index.json")
	ErrFileFieldMissing  = apierr.BadRequest("file field missing")
	ErrNotZSTDCompressed = apierr.BadRequest("file is not zstd compressed")
	ErrAlreadyUploaded   = apierr.Conflict("image already uploaded")
	ErrImageInUse        = apierr.Conflict("image is still in use by one or more servers")
	ErrImageDeleting     = apierr.Conflict("image is being deleted")
)
