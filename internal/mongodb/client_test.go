package mongodb

import (
	"testing"
	"time"
)

func TestNewClientRejectsMalformedURI(t *testing.T) {
	if _, err := NewClient("mongodb://[::1", time.Second); err == nil {
		t.Fatal("expected malformed MongoDB URI to be rejected")
	}
}
