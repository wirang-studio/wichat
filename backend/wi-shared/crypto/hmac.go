package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// BlindIndex computes a deterministic domain-separated HMAC-SHA256 hex digest
// for indexed lookup of encrypted PII columns (e.g. users.email_hmac).
func (k *Keyring) BlindIndex(domain, value string) string {
	if k == nil || len(k.hmacKey) == 0 {
		return ""
	}
	mac := hmac.New(sha256.New, k.hmacKey)
	_, _ = mac.Write([]byte(domain))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

// NormalizeEmailForIndex canonicalizes an email address before computing its blind index.
func NormalizeEmailForIndex(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}
