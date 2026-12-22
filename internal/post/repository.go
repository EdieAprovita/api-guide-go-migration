package post

import (
	"context"
	"errors"
)

var (
	ErrNotFound     = errors.New("post not found")
	ErrAlreadyLiked = errors.New("post already liked")
	ErrNotLiked     = errors.New("post not liked by user")
	ErrForbidden    = errors.New("post ownership required")
)

type Repository interface {
	FindByID(context.Context, string) (Post, error)
	Ready(context.Context) error
}
type Lister interface {
	List(context.Context) ([]Post, error)
}

type Creator interface {
	Create(context.Context, Post) (Post, error)
}

type Liker interface {
	Like(context.Context, string, string) ([]Like, error)
}

type Unliker interface {
	Unlike(context.Context, string, string) ([]Like, error)
}

type Commenter interface {
	Comment(context.Context, string, string, Comment) ([]Comment, error)
}

type UpdatePatch struct {
	Text   *string
	Name   *string
	Avatar *string
}

type Updater interface {
	Update(context.Context, string, string, UpdatePatch) (Post, error)
}

type Deleter interface {
	Delete(context.Context, string, string) (Post, error)
}

type OwnershipAudit struct {
	Scanned      int
	Owned        int
	MissingOwner int
	SampleIDs    []string
}

type OwnershipAuditor interface {
	AuditOwnership(context.Context, int) (OwnershipAudit, error)
}
