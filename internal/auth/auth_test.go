package auth

import (
	"testing"
	"time"
)

func TestHashAndVerifyPassword(t *testing.T) {
	svc := New("secret", time.Minute)

	hash, err := svc.HashPassword("test-password-123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "" {
		t.Fatal("HashPassword returned empty hash")
	}

	if !svc.VerifyPassword("test-password-123", hash) {
		t.Fatal("VerifyPassword should return true for correct password")
	}

	if svc.VerifyPassword("wrong-password", hash) {
		t.Fatal("VerifyPassword should return false for wrong password")
	}
}

func TestGenerateAccessToken(t *testing.T) {
	svc := New("test-secret-key", 15*time.Minute)

	token, err := svc.GenerateAccessToken("merchant-1", "test@example.com", "free")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateAccessToken returned empty token")
	}
}

func TestValidateAccessToken(t *testing.T) {
	svc := New("test-secret-key", 15*time.Minute)

	token, err := svc.GenerateAccessToken("merchant-1", "test@example.com", "free")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	claims, err := svc.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken failed: %v", err)
	}

	if claims.MerchantID != "merchant-1" {
		t.Errorf("expected merchant_id 'merchant-1', got '%s'", claims.MerchantID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", claims.Email)
	}
	if claims.Tier != "free" {
		t.Errorf("expected tier 'free', got '%s'", claims.Tier)
	}
}

func TestValidateAccessTokenInvalid(t *testing.T) {
	svc := New("test-secret-key", 15*time.Minute)

	_, err := svc.ValidateAccessToken("invalid-token")
	if err == nil {
		t.Fatal("ValidateAccessToken should fail for invalid token")
	}
}

func TestValidateAccessTokenWrongSecret(t *testing.T) {
	svc1 := New("secret-one", 15*time.Minute)
	svc2 := New("secret-two", 15*time.Minute)

	token, err := svc1.GenerateAccessToken("merchant-1", "test@example.com", "free")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	_, err = svc2.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("ValidateAccessToken should fail with wrong secret")
	}
}

func TestValidateAccessTokenExpired(t *testing.T) {
	svc := New("test-secret-key", -1*time.Minute)

	token, err := svc.GenerateAccessToken("merchant-1", "test@example.com", "free")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	_, err = svc.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("ValidateAccessToken should fail for expired token")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	svc := New("test-secret-key", 15*time.Minute)

	token, err := svc.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateRefreshToken returned empty token")
	}
}
