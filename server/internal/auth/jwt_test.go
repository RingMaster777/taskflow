package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func newTestManager() *JWTManager {
	return NewJWTManager([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute)
}

func TestAccessTokenRoundTrip(t *testing.T) {
	m := newTestManager()
	userID := uuid.New()

	token, err := m.NewAccessToken(userID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	got, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got != userID {
		t.Fatalf("got user %v, want %v", got, userID)
	}
}

func TestAccessTokenExpired(t *testing.T) {
	m := NewJWTManager([]byte("0123456789abcdef0123456789abcdef"), -time.Minute)
	token, err := m.NewAccessToken(uuid.New())
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, err := m.ParseAccessToken(token); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestAccessTokenWrongSecret(t *testing.T) {
	issuer := newTestManager()
	verifier := NewJWTManager([]byte("ffffffffffffffffffffffffffffffff"), 15*time.Minute)

	token, err := issuer.NewAccessToken(uuid.New())
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, err := verifier.ParseAccessToken(token); err == nil {
		t.Fatal("token signed with a different secret accepted")
	}
}

func TestAccessTokenRejectsAlgNone(t *testing.T) {
	m := newTestManager()
	claims := accessClaims{
		Type: tokenTypeAcc,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.New().String(),
			Issuer:    tokenIssuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	forged, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("forge: %v", err)
	}
	if _, err := m.ParseAccessToken(forged); err == nil {
		t.Fatal("alg=none token accepted")
	}
}

func TestAccessTokenRejectsGarbage(t *testing.T) {
	m := newTestManager()
	for _, s := range []string{"", "not-a-jwt", "aaa.bbb.ccc"} {
		if _, err := m.ParseAccessToken(s); err == nil {
			t.Fatalf("garbage token %q accepted", s)
		}
	}
}
