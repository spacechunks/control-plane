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

import "time"

type State string

func (s State) String() string {
	return string(s)
}

const (
	StateUploadPending State = "upload_pending"
	StateCreated       State = "created"
	StateDeleting      State = "deleting"
	StateError         State = "error"
)

type Image struct {
	ID         string
	Name       string
	Labels     map[string]string
	State      State
	UploadedAt *time.Time
	PushedAt   *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
