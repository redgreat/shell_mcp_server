package utils

import (
	"testing"
	"time"
)

func TestEncryptDecryptSecret(t *testing.T) {
	masterKey := "unit-test-master-key-32-bytes-long"
	plain := "ssh-super-secret-password!@#"

	enc, err := EncryptSecret(plain, masterKey)
	if err != nil {
		t.Fatalf("EncryptSecret failed: %v", err)
	}
	if enc == plain || enc == "" {
		t.Fatalf("expected encrypted output, got %q", enc)
	}

	dec, err := DecryptSecret(enc, masterKey)
	if err != nil {
		t.Fatalf("DecryptSecret failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("expected %q, got %q", plain, dec)
	}

	if _, err := DecryptSecret(enc, "wrong-master-key"); err == nil {
		t.Fatalf("expected decrypt error with wrong master key")
	}
}

func TestAccessKeyAndPassword(t *testing.T) {
	hash, err := HashPassword("admin123")
	if err != nil || !VerifyPassword("admin123", hash) {
		t.Fatalf("password hash/verify failed: err=%v", err)
	}
	if VerifyPassword("wrong", hash) {
		t.Fatalf("wrong password should not match")
	}

	plain, prefix, keyHash, err := GenerateAccessKey()
	if err != nil {
		t.Fatalf("GenerateAccessKey failed: %v", err)
	}
	if plain == "" || prefix == "" || len(keyHash) != 64 {
		t.Fatalf("unexpected access key parts: prefix=%s hashLen=%d", prefix, len(keyHash))
	}
	if HashAccessKey(plain) != keyHash {
		t.Fatalf("HashAccessKey mismatch")
	}
}

func TestJWTGenerateAndParse(t *testing.T) {
	secret := "unit-test-jwt-secret"
	token, jti, _, err := GenerateJWT(secret, 1, "admin", "admin", 2, time.Hour)
	if err != nil || token == "" || jti == "" {
		t.Fatalf("GenerateJWT failed: err=%v", err)
	}

	claims, err := ParseJWT(token, secret)
	if err != nil {
		t.Fatalf("ParseJWT failed: %v", err)
	}
	if claims.Username != "admin" || claims.RoleCode != "admin" || claims.TokenVersion != 2 || claims.JTI != jti {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
