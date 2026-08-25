// Package secrets generates URL-safe random tokens (refresh tokens, invite
// tokens). Cryptographic strength comes from crypto/rand.
package secrets

import (
	"crypto/rand"
	"encoding/base64"
)

// Token returns a new 256-bit random token, base64url-encoded (43 chars).
func Token() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
