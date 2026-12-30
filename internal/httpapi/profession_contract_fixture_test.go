package httpapi

import (
	"embed"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/profession"
)

//go:embed testdata/profession-by-id-cases.json
var professionContractFixture embed.FS

func TestProfessionByIDContractFixture(t *testing.T) {
	data, err := professionContractFixture.ReadFile("testdata/profession-by-id-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	id, _ := objectid.ObjectIDFromHex("000000000000000000000001")
	h := professionHandler(fakeProfessionRepository{item: profession.Profession{ID: id, ProfessionName: "Chef"}})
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
			repo := fakeProfessionRepository{item: profession.Profession{ID: id, ProfessionName: "Chef"}}
			if tc.Name == "missing_document" {
				repo.item = profession.Profession{}
			}
			res := httptest.NewRecorder()
			professionHandler(repo).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}
