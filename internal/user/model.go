package user

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID                  bson.ObjectID `bson:"_id" json:"_id"`
	Username            string        `bson:"username" json:"username"`
	FirstName           string        `bson:"firstName,omitempty" json:"firstName,omitempty"`
	LastName            string        `bson:"lastName,omitempty" json:"lastName,omitempty"`
	Email               string        `bson:"email" json:"email"`
	Password            string        `bson:"password" json:"-"`
	Role                string        `bson:"role" json:"role"`
	IsAdmin             bool          `bson:"isAdmin" json:"isAdmin"`
	IsActive            bool          `bson:"isActive" json:"isActive"`
	IsDeleted           bool          `bson:"isDeleted" json:"isDeleted"`
	Photo               string        `bson:"photo" json:"photo,omitempty"`
	ResetTokenHash      string        `bson:"resetTokenHash,omitempty" json:"-"`
	ResetTokenExpiresAt *time.Time    `bson:"resetTokenExpiresAt,omitempty" json:"-"`
	CreatedAt           time.Time     `bson:"createdAt" json:"createdAt,omitempty"`
	UpdatedAt           time.Time     `bson:"updatedAt" json:"updatedAt,omitempty"`
}

func (u User) Public() User {
	u.Password = ""
	return u
}
