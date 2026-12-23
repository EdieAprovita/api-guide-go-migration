package geopoint

import (
	"encoding/json"
	"testing"
)

func TestPointJSONRequiresTwoValidLongitudeLatitudeCoordinates(t *testing.T) {
	for _, raw := range []string{`{"type":"Point","coordinates":[-99.1,19.4]}`, `{"type":"Point","coordinates":[180,-90]}`} {
		var point Point
		if err := json.Unmarshal([]byte(raw), &point); err != nil {
			t.Errorf("valid point rejected: %s: %v", raw, err)
		}
	}
	for _, raw := range []string{`{"type":"LineString","coordinates":[0,0]}`, `{"type":"Point","coordinates":[1]}`, `{"type":"Point","coordinates":[1,2,3]}`, `{"type":"Point","coordinates":[181,0]}`, `{"type":"Point","coordinates":[0,-91]}`} {
		var point Point
		if err := json.Unmarshal([]byte(raw), &point); err == nil {
			t.Errorf("invalid point accepted: %s", raw)
		}
	}
}
