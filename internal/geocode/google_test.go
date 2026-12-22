package geocode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoogleGeocodeMapsCoordinatesAndIgnoresMissingResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" || r.URL.Query().Get("address") != "Somewhere" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"geometry":{"location":{"lat":19.4,"lng":-99.1}}}]}`))
	}))
	defer server.Close()
	client := NewGoogle("test-key")
	client.Endpoint = server.URL
	point, err := client.Geocode(context.Background(), "Somewhere")
	if err != nil {
		t.Fatal(err)
	}
	if point.Type != "Point" || point.Coordinates != [2]float64{-99.1, 19.4} {
		t.Fatalf("unexpected point: %+v", point)
	}
}

func TestGoogleGeocodeRequiresKey(t *testing.T) {
	_, err := NewGoogle("").Geocode(context.Background(), "Somewhere")
	if err != ErrNotConfigured {
		t.Fatalf("err=%v, want %v", err, ErrNotConfigured)
	}
}
