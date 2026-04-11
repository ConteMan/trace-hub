package observability

import (
	"crypto/rand"
	"encoding/hex"
)

// NewRequestID generates a random request identifier for tracing logs.
func NewRequestID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "req-fallback"
	}
	return "req-" + hex.EncodeToString(buf)
}
