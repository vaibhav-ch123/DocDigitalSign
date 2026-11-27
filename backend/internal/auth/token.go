package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

func digest(value string) []byte {
	hash := sha256.Sum256([]byte(value))
	return hash[:]
}

func token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
