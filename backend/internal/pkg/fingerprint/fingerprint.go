package fingerprint

import (
	"crypto/sha1"
	"fmt"
	"strings"
)

// Compute returns a hex SHA-1 fingerprint for the given fields.
func Compute(parts ...string) string {
	h := sha1.New()
	h.Write([]byte(strings.Join(parts, "|")))
	return fmt.Sprintf("%x", h.Sum(nil))
}
