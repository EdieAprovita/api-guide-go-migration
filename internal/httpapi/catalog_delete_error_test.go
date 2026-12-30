package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eacm/api-guide-go-migration/internal/business"
)

func TestWriteCatalogDeleteErrorMapsRelatedDataToConflict(t *testing.T) {
	response := httptest.NewRecorder()
	writeCatalogDeleteError(response, business.ErrConflict, business.ErrNotFound, business.ErrConflict, "Business not found", "Unable delete business")

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestWriteCatalogDeleteErrorPreservesNotFoundAndInternalErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "not found", err: business.ErrNotFound, want: http.StatusNotFound},
		{name: "internal", err: errors.New("database unavailable"), want: http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			writeCatalogDeleteError(response, test.err, business.ErrNotFound, business.ErrConflict, "Business not found", "Unable delete business")
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}
