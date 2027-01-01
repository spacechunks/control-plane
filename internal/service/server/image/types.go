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
