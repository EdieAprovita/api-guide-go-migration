package httpapi

import (
	"context"
	"strings"

	"github.com/eacm/api-guide-go-migration/internal/geocode"
)

func (h *Handler) geocodeAddress(ctx context.Context, address string) *geocode.Point {
	if h.geocoder == nil || strings.TrimSpace(address) == "" {
		return nil
	}
	point, err := h.geocoder.Geocode(ctx, address)
	if err != nil {
		return nil
	}
	return &point
}
