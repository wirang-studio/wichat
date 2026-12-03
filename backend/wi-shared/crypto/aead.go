package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const cipherPrefix = "enc:v"

// IsEncrypted reports whether value uses WiChat's versioned AEAD envelope framing.
func IsEncrypted(value string) bool {
	return strings.HasPrefix(value, cipherPrefix)
}

// Encrypt seals plaintext using AES-256-GCM under the keyring's active version.
func (k *Keyring) Encrypt(plaintext, aad []byte) (string, error) {
	if k == nil {
		return "", fmt.Errorf("%w: nil keyring", ErrInvalidKey)
	}
	key := k.keys[k.activeVersion]
	sealed, err := EncryptWithKey(key, plaintext, aad)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%d:%s", cipherPrefix, k.activeVersion, base64.RawStdEncoding.EncodeToString(sealed)), nil
}

// EncryptString seals a UTF-8 string using AES-256-GCM under the active key version.
func (k *Keyring) EncryptString(plaintext, aad string) (string, error) {
	return k.Encrypt([]byte(plaintext), []byte(aad))
}

// Decrypt opens a versioned AES-256-GCM envelope.
func (k *Keyring) Decrypt(ciphertext string, aad []byte) ([]byte, error) {
	if k == nil {
		return nil, fmt.Errorf("%w: nil keyring", ErrInvalidKey)
	}
	if !IsEncrypted(ciphertext) {
		return nil, fmt.Errorf("%w: missing prefix", ErrInvalidCiphertext)
	}
	rest := strings.TrimPrefix(ciphertext, cipherPrefix)
	sep := strings.IndexByte(rest, ':')
	if sep <= 0 {
		return nil, fmt.Errorf("%w: malformed version framing", ErrInvalidCiphertext)
	}
	ver, err := strconv.Atoi(rest[:sep])
	if err != nil || ver <= 0 {
		return nil, fmt.Errorf("%w: invalid version", ErrInvalidCiphertext)
	}
	key, ok := k.keys[ver]
	if !ok {
		return nil, fmt.Errorf("%w: version %d", ErrUnknownKeyVersion, ver)
	}
	raw, err := base64.RawStdEncoding.DecodeString(rest[sep+1:])
	if err != nil {
		return nil, fmt.Errorf("%w: base64 decode: %w", ErrInvalidCiphertext, err)
	}
	return DecryptWithKey(key, raw, aad)
}

// DecryptString opens a versioned AES-256-GCM envelope to a UTF-8 string.
func (k *Keyring) DecryptString(ciphertext, aad string) (string, error) {
	plain, err := k.Decrypt(ciphertext, []byte(aad))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// DecryptOrPlaintext decrypts value if it carries the encrypted envelope prefix,
// or returns it as-is (wasEncrypted=false) for legacy unencrypted rows during backfill.
func (k *Keyring) DecryptOrPlaintext(value, aad string) (plaintext string, wasEncrypted bool, err error) {
	if !IsEncrypted(value) {
		return value, false, nil
	}
	plain, err := k.DecryptString(value, aad)
	if err != nil {
		return "", true, err
	}
	return plain, true, nil
}

// GenerateDEK generates a random 32-byte data encryption key.
func GenerateDEK() ([]byte, error) {
	dek := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return nil, err
	}
	return dek, nil
}

// WrapDEK encrypts a 32-byte data encryption key under the keyring's active KEK.
func (k *Keyring) WrapDEK(dek, aad []byte) (string, error) {
	if len(dek) != keySize {
		return "", fmt.Errorf("%w: dek must be 32 bytes", ErrInvalidKey)
	}
	return k.Encrypt(dek, aad)
}

// UnwrapDEK decrypts a wrapped data encryption key.
func (k *Keyring) UnwrapDEK(wrapped string, aad []byte) ([]byte, error) {
	dek, err := k.Decrypt(wrapped, aad)
	if err != nil {
		return nil, err
	}
	if len(dek) != keySize {
		return nil, fmt.Errorf("%w: unwrapped dek length %d", ErrInvalidKey, len(dek))
	}
	return dek, nil
}

// EncryptWithKey seals plaintext using a raw 32-byte AES-256-GCM key (`nonce || ciphertext`).
func EncryptWithKey(key, plaintext, aad []byte) ([]byte, error) {
	if len(key) != keySize {
		return nil, fmt.Errorf("%w: expected 32-byte key", ErrInvalidKey)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// DecryptWithKey opens a `nonce || ciphertext` payload sealed by EncryptWithKey.
func DecryptWithKey(key, sealed, aad []byte) ([]byte, error) {
	if len(key) != keySize {
		return nil, fmt.Errorf("%w: expected 32-byte key", ErrInvalidKey)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(sealed) < nonceSize {
		return nil, fmt.Errorf("%w: short payload", ErrInvalidCiphertext)
	}
	nonce, ciphertext := sealed[:nonceSize], sealed[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}
	return plain, nil
}
