package geocode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrNotConfigured = errors.New("google maps api key is not configured")
var ErrNoResult = errors.New("no geocoding result")

type Point struct {
	Type        string
	Coordinates [2]float64
}

type Geocoder interface {
	Geocode(context.Context, string) (Point, error)
}

type Google struct {
	APIKey   string
	Client   *http.Client
	Endpoint string
}

func NewGoogle(apiKey string) *Google {
	return &Google{APIKey: apiKey, Client: &http.Client{Timeout: 4 * time.Second}, Endpoint: "https://maps.googleapis.com/maps/api/geocode/json"}
}

func (g *Google) Geocode(ctx context.Context, address string) (Point, error) {
	if g == nil || strings.TrimSpace(g.APIKey) == "" {
		return Point{}, ErrNotConfigured
	}
	endpoint := g.Endpoint
	if endpoint == "" {
		endpoint = "https://maps.googleapis.com/maps/api/geocode/json"
	}
	query := url.Values{"address": {strings.TrimSpace(address)}, "key": {g.APIKey}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return Point{}, err
	}
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 4 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Point{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Point{}, fmt.Errorf("geocoding http status %d", resp.StatusCode)
	}
	var payload struct {
		Status  string `json:"status"`
		Results []struct {
			Geometry struct {
				Location struct {
					Lat float64 `json:"lat"`
					Lng float64 `json:"lng"`
				} `json:"location"`
			} `json:"geometry"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return Point{}, err
	}
	if payload.Status != "OK" || len(payload.Results) == 0 {
		return Point{}, ErrNoResult
	}
	location := payload.Results[0].Geometry.Location
	return Point{Type: "Point", Coordinates: [2]float64{location.Lng, location.Lat}}, nil
}
