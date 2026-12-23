package geopoint

import (
	"encoding/json"
	"fmt"
)

type Point struct {
	Type        string     `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

func (p *Point) UnmarshalJSON(data []byte) error {
	var input struct {
		Type        string    `json:"type"`
		Coordinates []float64 `json:"coordinates"`
	}
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}
	if input.Type != "Point" || len(input.Coordinates) != 2 {
		return fmt.Errorf("GeoJSON location must be a Point with exactly two coordinates")
	}
	lon, lat := input.Coordinates[0], input.Coordinates[1]
	if lon < -180 || lon > 180 || lat < -90 || lat > 90 {
		return fmt.Errorf("GeoJSON coordinates are outside longitude/latitude bounds")
	}
	p.Type = input.Type
	p.Coordinates = [2]float64{lon, lat}
	return nil
}
