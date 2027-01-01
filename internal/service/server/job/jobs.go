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

package job

type CreateMinigameServer struct {
	ServerID string `json:"server_id"`
}

func (CreateMinigameServer) Kind() string {
	return "create_minigame_server"
}

type DeleteMinigameServer struct {
	ServerID string `json:"server_id"`
}

func (DeleteMinigameServer) Kind() string {
	return "delete_minigame_server"
}

type PushImage struct {
	ImageID string `json:"image_id"`
}

func (PushImage) Kind() string {
	return "push_image"
}

type DeleteImage struct {
	ImageID string `json:"image_id"`
}

func (DeleteImage) Kind() string {
	return "delete_image"
}
