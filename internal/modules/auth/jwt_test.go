package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenRoundTrip(t *testing.T) {
	manager := NewTokenManager([]byte("12345678901234567890123456789012"), time.Hour)
	userID := uuid.New()
	token, expiresAt, err := manager.Issue(userID, 3)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if !expiresAt.After(time.Now()) {
		t.Fatal("expected future expiration")
	}
	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != userID || claims.SessionVersion != 3 {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestTokenRejectsWrongSecret(t *testing.T) {
	issuer := NewTokenManager([]byte("12345678901234567890123456789012"), time.Hour)
	parser := NewTokenManager([]byte("abcdefghijklmnopqrstuvwxyzABCDEF"), time.Hour)
	token, _, err := issuer.Issue(uuid.New(), 1)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := parser.Parse(token); err == nil {
		t.Fatal("Parse() expected wrong-secret error")
	}
}

func TestTokenRejectsExpiredToken(t *testing.T) {
	manager := NewTokenManager([]byte("12345678901234567890123456789012"), -time.Minute)
	token, _, err := manager.Issue(uuid.New(), 1)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := manager.Parse(token); err == nil {
		t.Fatal("Parse() expected expiration error")
	}
}
