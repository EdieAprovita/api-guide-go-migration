package objectid

import (
	"encoding/json"
	"testing"
)

func TestObjectIDHexJSONAndValidation(t *testing.T) {
	const want = "0123456789abcdef01234567"
	id, err := ObjectIDFromHex(want)
	if err != nil {
		t.Fatal(err)
	}
	if id.Hex() != want || id.IsZero() || !IsObjectIDHex(want) {
		t.Fatalf("parsed ID = %q, zero=%t, valid=%t", id.Hex(), id.IsZero(), IsObjectIDHex(want))
	}

	data, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ObjectID
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != id {
		t.Fatalf("JSON round trip = %q, want %q", decoded.Hex(), want)
	}
}

func TestObjectIDRejectsInvalidHex(t *testing.T) {
	for _, value := range []string{"", "0123", "0123456789abcdef0123456g"} {
		if IsObjectIDHex(value) {
			t.Errorf("IsObjectIDHex(%q) = true", value)
		}
		if _, err := ObjectIDFromHex(value); err == nil {
			t.Errorf("ObjectIDFromHex(%q) succeeded", value)
		}
	}
}

func TestObjectIDHexNormalizesUppercase(t *testing.T) {
	id, err := ObjectIDFromHex("0123456789ABCDEF01234567")
	if err != nil {
		t.Fatal(err)
	}
	if got := id.Hex(); got != "0123456789abcdef01234567" {
		t.Fatalf("normalized ID = %q", got)
	}
}

func TestNewObjectIDIsNonZeroAndUnique(t *testing.T) {
	first, second := NewObjectID(), NewObjectID()
	if first.IsZero() || second.IsZero() || first == second {
		t.Fatalf("generated IDs = %q and %q", first.Hex(), second.Hex())
	}
}
