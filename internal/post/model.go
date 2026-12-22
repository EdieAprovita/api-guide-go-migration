package post

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Like struct {
	Username bson.ObjectID `bson:"username" json:"username"`
}

type Comment struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Username bson.ObjectID `bson:"username" json:"username"`
	Text     string        `bson:"text" json:"text"`
	Name     string        `bson:"name,omitempty" json:"name,omitempty"`
	Avatar   string        `bson:"avatar,omitempty" json:"avatar,omitempty"`
	Date     *time.Time    `bson:"date,omitempty" json:"date,omitempty"`
}

// Post mirrors the persisted TypeScript Post model.
type Post struct {
	ID        bson.ObjectID  `bson:"_id" json:"_id"`
	Username  *bson.ObjectID `bson:"username,omitempty" json:"username,omitempty"`
	Text      string         `bson:"text" json:"text"`
	Name      string         `bson:"name,omitempty" json:"name,omitempty"`
	Avatar    string         `bson:"avatar,omitempty" json:"avatar,omitempty"`
	Likes     []Like         `bson:"likes" json:"likes"`
	Comments  []Comment      `bson:"comments" json:"comments"`
	Date      *time.Time     `bson:"date,omitempty" json:"date,omitempty"`
	CreatedAt time.Time      `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time      `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
