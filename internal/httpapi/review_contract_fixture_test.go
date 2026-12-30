package httpapi

import (
	"embed"
	"encoding/json"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/review"
)

//go:embed testdata/review-by-id-cases.json
var reviewContractFixture embed.FS

func TestReviewByIDContractFixture(t *testing.T) {
	data, err := reviewContractFixture.ReadFile("testdata/review-by-id-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []contractCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	id, _ := objectid.ObjectIDFromHex("000000000000000000000001")
	item := review.Review{ID: id, Rating: 5, Title: "Excelente", Content: "Muy recomendable", RecommendedDishes: []string{}, Tags: []string{}, HelpfulVotes: []objectid.ObjectID{}}
	h := reviewHandler(fakeReviewRepository{item: item})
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
			repo := fakeReviewRepository{item: item}
			if tc.Name == "missing_document" {
				repo.item = review.Review{}
			}
			res := httptest.NewRecorder()
			reviewHandler(repo).ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.Path, nil))
			if res.Code != tc.ExpectedStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.ExpectedStatus)
			}
		})
	}
}
