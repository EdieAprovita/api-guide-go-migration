package market

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/eacm/api-guide-go-migration/internal/geopoint"
)

type GeoJSONPoint = geopoint.Point

type Market struct {
	ID         objectid.ObjectID   `json:"_id"`
	MarketName string              `json:"marketName"`
	Author     objectid.ObjectID   `json:"author"`
	Address    string              `json:"address"`
	Location   *GeoJSONPoint       `json:"location,omitempty"`
	Image      string              `json:"image,omitempty"`
	TypeMarket string              `json:"typeMarket"`
	Reviews    []objectid.ObjectID `json:"reviews,omitempty"`
	Rating     float64             `json:"rating"`
	NumReviews int                 `json:"numReviews"`
	CreatedAt  time.Time           `json:"createdAt,omitempty"`
	UpdatedAt  time.Time           `json:"updatedAt,omitempty"`
}
