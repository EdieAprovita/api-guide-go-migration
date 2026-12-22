package httpapi

import (
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/market"
)

//go:embed testdata/market-list-cases.json
var marketListContractFixture embed.FS

func TestMarketListContractFixture(t *testing.T) {
	data, err := marketListContractFixture.ReadFile("testdata/market-list-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	h := NewHandlerWithCatalogAndMarket(fakeRepository{}, nil, nil, fakeMarketRepository{items: []market.Market{}})
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			res := httptest.NewRecorder()
			h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}
