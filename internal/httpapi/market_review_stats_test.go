package httpapi

import (
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/review"
)

func TestMarketReviewStats(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, fakeMarketRepository{item: market.Market{ID: id, MarketName: "Mercado Verde"}}, nil, nil, nil, nil, nil, fakeReviewRepository{})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/markets/"+id.Hex()+"/reviews/stats", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

func TestMarketReviewStatsMissingMarket(t *testing.T) {
	h := NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, fakeMarketRepository{}, nil, nil, nil, nil, nil, fakeReviewRepository{})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/markets/"+objectid.NewObjectID().Hex()+"/reviews/stats", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusNotFound)
	}
}

var _ review.StatsRepository = fakeReviewRepository{}
