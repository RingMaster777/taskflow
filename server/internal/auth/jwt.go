package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	tokenIssuer  = "taskflow"
	tokenTypeAcc = "access"
)

// ErrInvalidAccessToken is returned for any token that fails parsing or
// validation; callers should not distinguish causes beyond logging.
var ErrInvalidAccessToken = errors.New("invalid access token")

// accessClaims is the JWT claim set. The user ID travels as the registered
// subject so standard validators apply; typ guards against a future token
// type being replayed as an access token.
type accessClaims struct {
	Type string `json:"typ"`
	jwt.RegisteredClaims
}

// JWTManager issues and verifies short-lived HS256 access tokens.
type JWTManager struct {
	secret    []byte
	accessTTL time.Duration
}

// NewJWTManager builds a manager. The secret comes from config (min 32
// bytes) and the TTL is short — access tokens are stateless and can only be
// invalidated by expiry, so revocation work is delegated to refresh tokens.
func NewJWTManager(secret []byte, accessTTL time.Duration) *JWTManager {
	return &JWTManager{secret: secret, accessTTL: accessTTL}
}

// AccessTTL returns the configured access-token lifetime.
func (m *JWTManager) AccessTTL() time.Duration { return m.accessTTL }

// NewAccessToken signs a fresh access token for userID.
func (m *JWTManager) NewAccessToken(userID uuid.UUID) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Type: tokenTypeAcc,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    tokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// ParseAccessToken verifies signature, algorithm, expiry, issuer and token
// type, returning the user ID from the subject claim.
func (m *JWTManager) ParseAccessToken(tokenString string) (uuid.UUID, error) {
	claims := &accessClaims{}
	_, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // blocks alg-confusion attacks, incl. alg=none
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return uuid.Nil, ErrInvalidAccessToken
	}
	if claims.Type != tokenTypeAcc {
		return uuid.Nil, ErrInvalidAccessToken
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, ErrInvalidAccessToken
	}
	return userID, nil
}
