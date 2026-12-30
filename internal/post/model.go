package post

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

type Like struct {
	Username objectid.ObjectID `json:"username"`
}

type Comment struct {
	ID       objectid.ObjectID `json:"id,omitempty"`
	Username objectid.ObjectID `json:"username"`
	Text     string            `json:"text"`
	Name     string            `json:"name,omitempty"`
	Avatar   string            `json:"avatar,omitempty"`
	Date     *time.Time        `json:"date,omitempty"`
}

// Post mirrors the persisted TypeScript Post model.
type Post struct {
	ID        objectid.ObjectID  `json:"_id"`
	Username  *objectid.ObjectID `json:"username,omitempty"`
	Text      string             `json:"text"`
	Name      string             `json:"name,omitempty"`
	Avatar    string             `json:"avatar,omitempty"`
	Likes     []Like             `json:"likes"`
	Comments  []Comment          `json:"comments"`
	Date      *time.Time         `json:"date,omitempty"`
	CreatedAt time.Time          `json:"createdAt,omitempty"`
	UpdatedAt time.Time          `json:"updatedAt,omitempty"`
}
