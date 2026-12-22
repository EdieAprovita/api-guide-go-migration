package review

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("review not found")
var ErrConflict = errors.New("review already exists")
var ErrForbidden = errors.New("review ownership required")
var ErrAlreadyHelpful = errors.New("user already voted this review helpful")
var ErrHelpfulNotFound = errors.New("helpful vote not found")

type Repository interface {
	FindByID(context.Context, string) (Review, error)
	Ready(context.Context) error
}

type Creator interface {
	Create(context.Context, Review) (Review, error)
}

type UpdatePatch struct {
	Rating            *int
	Title             *string
	Content           *string
	VisitDate         *time.Time
	VisitDateSet      bool
	RecommendedDishes *[]string
	Tags              *[]string
}

type Updater interface {
	Update(context.Context, string, string, UpdatePatch) (Review, error)
}

type Deleter interface {
	Delete(context.Context, string, string) (Review, error)
}

type HelpfulVoter interface {
	AddHelpful(context.Context, string, string) (Review, error)
	RemoveHelpful(context.Context, string, string) (Review, error)
}

type Stats struct {
	TotalReviews       int            `json:"totalReviews"`
	AverageRating      float64        `json:"averageRating"`
	RatingDistribution map[string]int `json:"ratingDistribution"`
}

type StatsRepository interface {
	Repository
	GetStats(context.Context, string, string) (Stats, error)
}

type Pagination struct {
	CurrentPage  int  `json:"currentPage"`
	TotalPages   int  `json:"totalPages"`
	TotalItems   int  `json:"totalItems"`
	ItemsPerPage int  `json:"itemsPerPage"`
	HasNext      bool `json:"hasNext"`
	HasPrevious  bool `json:"hasPrevious"`
}

type ListResult struct {
	Data       []Review   `json:"data"`
	Pagination Pagination `json:"pagination"`
}

type ListRepository interface {
	Repository
	ListByEntity(context.Context, string, string, int, int, *int, string) (ListResult, error)
}

// TopRatedRepository exposes the public top-rated review projection.
type TopRatedRepository interface {
	Repository
	TopRated(context.Context, string) ([]Review, error)
}
