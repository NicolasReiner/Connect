package auth

import (
	"strings"
	"testing"
)

func TestArgon2HasherRoundTrip(t *testing.T) {
	hasher := NewArgon2Hasher()
	hash, err := hasher.Hash("ConnectDemo2026!")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Errorf("Hash() = %q, want Argon2id parameters", hash)
	}
	if !hasher.Verify("ConnectDemo2026!", hash) {
		t.Error("Verify() = false for the correct password")
	}
	if hasher.Verify("wrong-password", hash) {
		t.Error("Verify() = true for a wrong password")
	}
	if hasher.Verify("ConnectDemo2026!", "not-a-hash") {
		t.Error("Verify() = true for a malformed hash")
	}
}

func TestArgon2HasherUsesRandomSalt(t *testing.T) {
	hasher := NewArgon2Hasher()
	first, _ := hasher.Hash("same-password")
	second, _ := hasher.Hash("same-password")
	if first == second {
		t.Fatal("two hashes of the same password are identical")
	}
}

func TestRandomTokenReturnsRawAndHashedValues(t *testing.T) {
	raw, hash, err := RandomToken()
	if err != nil {
		t.Fatalf("RandomToken() error = %v", err)
	}
	if len(raw) < 32 {
		t.Errorf("raw token too short: %q", raw)
	}
	if hash != HashToken(raw) {
		t.Error("returned hash does not match HashToken(raw)")
	}
	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64 hex chars", len(hash))
	}
	other, _, _ := RandomToken()
	if raw == other {
		t.Error("RandomToken() returned the same token twice")
	}
}
