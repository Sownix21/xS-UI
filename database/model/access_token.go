package model

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
)

// Sample 32-character alphanumeric tokens uniformly, requiring all three character classes.
func NewAccessToken() string {
	var entropy [24]byte
	for {
		rand.Read(entropy[:])
		token := base64.RawStdEncoding.EncodeToString(entropy[:])
		if !strings.ContainsAny(token, "+/") &&
			strings.ContainsAny(token, "abcdefghijklmnopqrstuvwxyz") &&
			strings.ContainsAny(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") &&
			strings.ContainsAny(token, "0123456789") {
			return token
		}
	}
}
