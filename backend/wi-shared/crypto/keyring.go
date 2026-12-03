package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const keySize = 32

var (
	// ErrInvalidKey is returned when a configured encryption key is malformed or not 32 bytes.
	ErrInvalidKey = errors.New("crypto: invalid key")
	// ErrUnknownKeyVersion is returned when ciphertext references a key version absent from the keyring.
	ErrUnknownKeyVersion = errors.New("crypto: unknown key version")
	// ErrInvalidCiphertext is returned when ciphertext framing or authentication fails.
	ErrInvalidCiphertext = errors.New("crypto: invalid ciphertext")
)

// Config configures a versioned AES-256-GCM keyring and blind-index HMAC key.
type Config struct {
	ActiveVersion int
	Keys          map[int]string
	HMACKey       string
}

// Keyring holds versioned 32-byte master keys (KEKs) and a 32-byte HMAC key.
type Keyring struct {
	activeVersion int
	keys          map[int][]byte
	hmacKey       []byte
}

// NewKeyring validates cfg and builds a Keyring.
func NewKeyring(cfg Config) (*Keyring, error) {
	if len(cfg.Keys) == 0 {
		return nil, fmt.Errorf("%w: at least one key is required", ErrInvalidKey)
	}
	if cfg.ActiveVersion <= 0 {
		return nil, fmt.Errorf("%w: active version must be positive", ErrInvalidKey)
	}

	keys := make(map[int][]byte, len(cfg.Keys))
	for ver, raw := range cfg.Keys {
		if ver <= 0 {
			return nil, fmt.Errorf("%w: key version %d must be positive", ErrInvalidKey, ver)
		}
		decoded, err := decodeKeyMaterial(raw)
		if err != nil {
			return nil, fmt.Errorf("%w (version %d): %w", ErrInvalidKey, ver, err)
		}
		keys[ver] = decoded
	}

	activeKey, ok := keys[cfg.ActiveVersion]
	if !ok {
		return nil, fmt.Errorf("%w: active version %d not found in keys", ErrUnknownKeyVersion, cfg.ActiveVersion)
	}

	var hmacKey []byte
	if strings.TrimSpace(cfg.HMACKey) != "" {
		decoded, err := decodeKeyMaterial(cfg.HMACKey)
		if err != nil {
			return nil, fmt.Errorf("%w (hmac): %w", ErrInvalidKey, err)
		}
		hmacKey = decoded
	} else {
		mac := hmac.New(sha256.New, activeKey)
		_, _ = mac.Write([]byte("wichat:blind-index:v1"))
		hmacKey = mac.Sum(nil)
	}

	return &Keyring{
		activeVersion: cfg.ActiveVersion,
		keys:          keys,
		hmacKey:       hmacKey,
	}, nil
}

// LoadConfigFromEnv loads keyring config from `<prefix>_CRYPTO_KEYS` (e.g. "1:<b64>,2:<b64>"),
// `<prefix>_CRYPTO_KEY` (shorthand for version 1), `<prefix>_CRYPTO_ACTIVE_VERSION`, and `<prefix>_CRYPTO_HMAC_KEY`.
// If prefix is empty, "WICHAT" is used. Returns (Config{}, false, nil) when no keys are configured.
func LoadConfigFromEnv(prefix string) (Config, bool, error) {
	p := strings.TrimSpace(prefix)
	if p == "" {
		p = "WICHAT"
	}
	p = strings.TrimSuffix(p, "_")

	rawKeys := strings.TrimSpace(os.Getenv(p + "_CRYPTO_KEYS"))
	singleKey := strings.TrimSpace(os.Getenv(p + "_CRYPTO_KEY"))
	rawVer := strings.TrimSpace(os.Getenv(p + "_CRYPTO_ACTIVE_VERSION"))
	hmacKey := strings.TrimSpace(os.Getenv(p + "_CRYPTO_HMAC_KEY"))

	if rawKeys == "" && singleKey == "" {
		return Config{}, false, nil
	}

	keys := make(map[int]string)
	if rawKeys != "" {
		parsed, err := ParseKeysEnv(rawKeys)
		if err != nil {
			return Config{}, false, err
		}
		for k, v := range parsed {
			keys[k] = v
		}
	}
	if singleKey != "" {
		if _, exists := keys[1]; !exists {
			keys[1] = singleKey
		}
	}

	activeVer := 1
	if rawVer != "" {
		v, err := strconv.Atoi(rawVer)
		if err != nil || v <= 0 {
			return Config{}, false, fmt.Errorf("%w: invalid %s_CRYPTO_ACTIVE_VERSION %q", ErrInvalidKey, p, rawVer)
		}
		activeVer = v
	} else if len(keys) > 0 {
		for v := range keys {
			if v > activeVer {
				activeVer = v
			}
		}
	}

	return Config{
		ActiveVersion: activeVer,
		Keys:          keys,
		HMACKey:       hmacKey,
	}, true, nil
}

// ParseKeysEnv parses comma-separated `<version>:<key>` entries.
func ParseKeysEnv(raw string) (map[int]string, error) {
	out := make(map[int]string)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		idx := strings.IndexByte(part, ':')
		if idx <= 0 {
			return nil, fmt.Errorf("%w: expected version:key pair, got %q", ErrInvalidKey, part)
		}
		ver, err := strconv.Atoi(strings.TrimSpace(part[:idx]))
		if err != nil || ver <= 0 {
			return nil, fmt.Errorf("%w: invalid version in %q", ErrInvalidKey, part)
		}
		keyVal := strings.TrimSpace(part[idx+1:])
		if keyVal == "" {
			return nil, fmt.Errorf("%w: empty key for version %d", ErrInvalidKey, ver)
		}
		out[ver] = keyVal
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: no keys parsed", ErrInvalidKey)
	}
	return out, nil
}

// ActiveVersion returns the key version used for new encryptions.
func (k *Keyring) ActiveVersion() int {
	if k == nil {
		return 0
	}
	return k.activeVersion
}

func decodeKeyMaterial(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if len(s) == keySize*2 {
		if b, err := hex.DecodeString(s); err == nil && len(b) == keySize {
			return b, nil
		}
	}
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil && len(b) == keySize {
			return b, nil
		}
	}
	return nil, fmt.Errorf("expected 32-byte base64 or 64-char hex key")
}
