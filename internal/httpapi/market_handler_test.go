package httpapi

import (
	"context"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
	"github.com/eacm/api-guide-go-migration/internal/doctor"
	"github.com/eacm/api-guide-go-migration/internal/market"
	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

type fakeMarketRepository struct {
	item  market.Market
	items []market.Market
	err   error
}

func (f fakeMarketRepository) FindByID(context.Context, string) (market.Market, error) {
	if f.item.ID.IsZero() {
		return market.Market{}, market.ErrNotFound
	}
	return f.item, nil
}

func (fakeMarketRepository) Ready(context.Context) error { return nil }
func (f fakeMarketRepository) List(context.Context) ([]market.Market, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}

func TestMarketList(t *testing.T) {
	h := NewHandlerWithCatalogAndMarket(fakeRepository{}, nil, nil, fakeMarketRepository{items: []market.Market{{MarketName: "Mercado Verde"}}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/markets/", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	var body struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    []market.Market `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Message != "Markets fetched successfully" || len(body.Data) != 1 {
		t.Fatalf("unexpected response: %+v", body)
	}
}

func TestMarketByID(t *testing.T) {
	id := objectid.NewObjectID()
	h := NewHandlerWithCatalogAndMarket(fakeRepository{}, nil, nil, fakeMarketRepository{item: market.Market{ID: id, MarketName: "Mercado Verde"}})
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/markets/"+id.Hex(), nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status = %d", res.Code)
	}
}

func TestMarketByIDValidationAndNotFound(t *testing.T) {
	h := NewHandlerWithCatalogAndMarket(fakeRepository{}, nil, nil, fakeMarketRepository{})
	for _, test := range []struct {
		path   string
		status int
	}{
		{"/api/v1/markets/not-an-object-id", http.StatusNotFound},
		{"/api/v1/markets/" + objectid.NewObjectID().Hex(), http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
		if res.Code != test.status {
			t.Errorf("%s status = %d, want %d", test.path, res.Code, test.status)
		}
	}
}

var _ business.Repository = fakeBusinessRepository{}
var _ doctor.Repository = fakeDoctorRepository{}
var _ market.Repository = fakeMarketRepository{}
var _ restaurant.Repository = fakeRepository{}
