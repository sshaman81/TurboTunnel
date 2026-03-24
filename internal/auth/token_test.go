package auth

import "testing"

func TestRandomHexLength(t *testing.T) {
	value, err := randomHex(16)
	if err != nil {
		t.Fatalf("randomHex error: %v", err)
	}
	if len(value) != 32 {
		t.Fatalf("expected 32 hex chars, got %d", len(value))
	}
}
