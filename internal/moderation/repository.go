package moderation

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"
)

var ErrDuplicate = errors.New("review already reported by this user")
var ErrNotFound = errors.New("review report not found")

type Resolution struct {
	Status  string            `json:"status"`
	AdminID objectid.ObjectID `json:"adminId"`
	Note    string            `json:"note"`
	At      time.Time         `json:"at"`
}

type Report struct {
	ID         objectid.ObjectID `json:"id"`
	ReviewID   objectid.ObjectID `json:"reviewId"`
	ReporterID objectid.ObjectID `json:"reporterId"`
	Reason     string            `json:"reason"`
	Details    string            `json:"details,omitempty"`
	Status     string            `json:"status"`
	History    []Resolution      `json:"history"`
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type Repository interface {
	EnsureIndexes(context.Context) error
	Create(context.Context, Report) (Report, error)
	List(context.Context, string, int, int) ([]Report, int, error)
	Resolve(context.Context, objectid.ObjectID, Resolution) (Report, error)
}
