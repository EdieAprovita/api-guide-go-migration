package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/review"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMarketReviews(t *testing.T) {
	id := bson.NewObjectID()
	h := NewHandlerWithCatalogAndReview(fakeRepository{}, nil, nil, fakeMarketRepository{item: market.Market{ID: id, MarketName: "Mercado Verde"}}, nil, nil, nil, nil, nil, fakeReviewRepository{})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/markets/"+id.Hex()+"/reviews?page=2&limit=5&rating=5&sort=-rating", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
}

var _ review.ListRepository = fakeReviewRepository{}
