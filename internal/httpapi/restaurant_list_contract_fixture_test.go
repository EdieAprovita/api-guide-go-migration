package httpapi

import (
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/restaurant"
)

//go:embed testdata/restaurant-list-cases.json
var restaurantListContractFixture embed.FS

func TestRestaurantListContractFixture(t *testing.T) {
	data, err := restaurantListContractFixture.ReadFile("testdata/restaurant-list-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}

	h := NewHandler(fakeRepository{items: []restaurant.Restaurant{{RestaurantName: "Verde"}}})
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
