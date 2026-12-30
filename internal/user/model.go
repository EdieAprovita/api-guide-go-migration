package user

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

type User struct {
	ID                  objectid.ObjectID `json:"_id"`
	Username            string            `json:"username"`
	FirstName           string            `json:"firstName,omitempty"`
	LastName            string            `json:"lastName,omitempty"`
	Email               string            `json:"email"`
	Password            string            `json:"-"`
	Role                string            `json:"role"`
	IsAdmin             bool              `json:"isAdmin"`
	IsActive            bool              `json:"isActive"`
	IsDeleted           bool              `json:"isDeleted"`
	Photo               string            `json:"photo,omitempty"`
	ResetTokenHash      string            `json:"-"`
	ResetTokenExpiresAt *time.Time        `json:"-"`
	CreatedAt           time.Time         `json:"createdAt,omitempty"`
	UpdatedAt           time.Time         `json:"updatedAt,omitempty"`
}

func (u User) Public() User {
	u.Password = ""
	return u
}
