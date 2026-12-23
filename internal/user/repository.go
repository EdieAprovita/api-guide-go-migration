package user

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("user not found")
	ErrConflict = errors.New("user already exists")
	ErrInactive = errors.New("user inactive")
)

type Repository interface {
	FindByEmail(context.Context, string) (User, error)
	FindByID(context.Context, string) (User, error)
	Create(context.Context, User) (User, error)
}

type ProfileUpdate struct {
	Username  *string
	FirstName *string
	LastName  *string
}

type ProfileUpdater interface {
	UpdateProfile(context.Context, string, ProfileUpdate) (User, error)
}

type PasswordResetStore interface {
	SetPasswordReset(context.Context, string, string, time.Time) (bool, error)
	FindByResetToken(context.Context, string) (User, error)
	ConsumePasswordReset(context.Context, string, string) (string, bool, error)
}

type AdminRepository interface {
	List(context.Context) ([]User, error)
	Delete(context.Context, string) error
}
