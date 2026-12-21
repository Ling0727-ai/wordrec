package crypto

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	salt, err := GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt failed: %v", err)
	}
	hash := HashPassword("secret123", salt)
	if !VerifyPassword("secret123", salt, hash) {
		t.Fatal("expected correct password to verify")
	}
	if VerifyPassword("wrong", salt, hash) {
		t.Fatal("expected wrong password to fail verification")
	}
}

func TestGenerateInviteCode(t *testing.T) {
	code, err := GenerateInviteCode(8)
	if err != nil {
		t.Fatalf("GenerateInviteCode failed: %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("expected length 8, got %d", len(code))
	}
}
