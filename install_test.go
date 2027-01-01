package main

import (
	"encoding/hex"
	"testing"
)

func TestGenerateSecret(t *testing.T) {
	secret := generateSecret()
	if len(secret) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(secret))
	}
	if _, err := hex.DecodeString(secret); err != nil {
		t.Fatalf("secret is not valid hex: %v", err)
	}
}
