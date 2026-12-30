package objectid

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
)

const HexLength = 24

// ObjectID preserves the API's 24-character identifier format.
type ObjectID [12]byte

func NewObjectID() ObjectID {
	var id ObjectID
	if _, err := rand.Read(id[:]); err != nil {
		panic("generate object ID: " + err.Error())
	}
	return id
}

func ObjectIDFromHex(value string) (ObjectID, error) {
	var id ObjectID
	if len(value) != HexLength {
		return id, errors.New("object ID must contain 24 hexadecimal characters")
	}
	if _, err := hex.Decode(id[:], []byte(value)); err != nil {
		return ObjectID{}, errors.New("object ID must contain 24 hexadecimal characters")
	}
	return id, nil
}

func IsObjectIDHex(value string) bool {
	_, err := ObjectIDFromHex(value)
	return err == nil
}

func (id ObjectID) Hex() string {
	return hex.EncodeToString(id[:])
}

func (id ObjectID) String() string {
	return id.Hex()
}

func (id ObjectID) IsZero() bool {
	return id == ObjectID{}
}

func (id ObjectID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.Hex())
}

func (id *ObjectID) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return errors.New("object ID must be a JSON string")
	}
	parsed, err := ObjectIDFromHex(value)
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}

func (id ObjectID) MarshalText() ([]byte, error) {
	return []byte(id.Hex()), nil
}

func (id *ObjectID) UnmarshalText(data []byte) error {
	parsed, err := ObjectIDFromHex(string(data))
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}
