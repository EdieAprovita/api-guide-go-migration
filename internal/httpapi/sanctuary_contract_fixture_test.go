package httpapi

import (
	"embed"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/sanctuary"
)

//go:embed testdata/sanctuary-by-id-cases.json
var sanctuaryContractFixture embed.FS

func TestSanctuaryByIDContractFixture(t *testing.T) {
	data, err := sanctuaryContractFixture.ReadFile("testdata/sanctuary-by-id-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	id, _ := objectid.ObjectIDFromHex("000000000000000000000001")
	h := sanctuaryHandler(fakeSanctuaryRepository{item: sanctuary.Sanctuary{ID: id, SanctuaryName: "Hogar Verde"}})
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Name == "conditional_not_modified" {
				first := httptest.NewRecorder()
				h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, tc.Path, nil))
				req := httptest.NewRequest(http.MethodGet, tc.Path, nil)
				req.Header.Set("If-None-Match", first.Header().Get("ETag"))
				res := httptest.NewRecorder()
				h.ServeHTTP(res, req)
				if res.Code != tc.ExpectedStatus {
					t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
				}
				return
			}
			repo := fakeSanctuaryRepository{item: sanctuary.Sanctuary{ID: id, SanctuaryName: "Hogar Verde"}}
			if tc.Name == "missing_document" {
				repo.item = sanctuary.Sanctuary{}
			}
			res := httptest.NewRecorder()
			sanctuaryHandler(repo).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}
