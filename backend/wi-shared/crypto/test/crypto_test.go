package crypto_test

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"testing"

	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
)

func randomKeyB64(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func randomKeyHex(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func TestEncryptDecryptAndKeyRotation(t *testing.T) {
	t.Parallel()

	k1 := randomKeyB64(t)
	k2 := randomKeyHex(t)

	krV1, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 1,
		Keys:          map[int]string{1: k1},
	})
	if err != nil {
		t.Fatalf("NewKeyring v1: %v", err)
	}
	if krV1.ActiveVersion() != 1 {
		t.Fatalf("expected active version 1, got %d", krV1.ActiveVersion())
	}

	ctV1, err := krV1.EncryptString("alice@example.com", "users.email:u1")
	if err != nil {
		t.Fatalf("EncryptString: %v", err)
	}
	if !wicrypto.IsEncrypted(ctV1) {
		t.Fatalf("expected encrypted prefix, got %q", ctV1)
	}

	// Wrong AAD must fail authentication.
	if _, err := krV1.DecryptString(ctV1, "users.email:u2"); !errors.Is(err, wicrypto.ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for wrong AAD, got %v", err)
	}

	// Rotate to v2 while retaining v1 for decryption.
	krV2, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 2,
		Keys:          map[int]string{1: k1, 2: k2},
	})
	if err != nil {
		t.Fatalf("NewKeyring v2: %v", err)
	}

	plain, wasEnc, err := krV2.DecryptOrPlaintext(ctV1, "users.email:u1")
	if err != nil || !wasEnc || plain != "alice@example.com" {
		t.Fatalf("DecryptOrPlaintext v1: plain=%q wasEnc=%v err=%v", plain, wasEnc, err)
	}

	// Legacy unencrypted row passes through cleanly.
	legacy, wasEnc, err := krV2.DecryptOrPlaintext("legacy@example.com", "users.email:u1")
	if err != nil || wasEnc || legacy != "legacy@example.com" {
		t.Fatalf("DecryptOrPlaintext legacy: plain=%q wasEnc=%v err=%v", legacy, wasEnc, err)
	}

	// Unknown version fails with ErrUnknownKeyVersion.
	krOnlyV2, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 2,
		Keys:          map[int]string{2: k2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := krOnlyV2.DecryptString(ctV1, "users.email:u1"); !errors.Is(err, wicrypto.ErrUnknownKeyVersion) {
		t.Fatalf("expected ErrUnknownKeyVersion, got %v", err)
	}
}

func TestEnvelopeDEKAndBinaryPayload(t *testing.T) {
	t.Parallel()

	kr, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 1,
		Keys:          map[int]string{1: randomKeyB64(t)},
	})
	if err != nil {
		t.Fatal(err)
	}

	dek, err := wicrypto.GenerateDEK()
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := kr.WrapDEK(dek, []byte("channel:c1"))
	if err != nil {
		t.Fatal(err)
	}
	unwrapped, err := kr.UnwrapDEK(wrapped, []byte("channel:c1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dek, unwrapped) {
		t.Fatal("unwrapped DEK mismatch")
	}

	payload := []byte("secret attachment bytes")
	sealed, err := wicrypto.EncryptWithKey(unwrapped, payload, []byte("att:a1"))
	if err != nil {
		t.Fatal(err)
	}
	opened, err := wicrypto.DecryptWithKey(unwrapped, sealed, []byte("att:a1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, opened) {
		t.Fatal("decrypted attachment mismatch")
	}
}

func TestBlindIndexAndEnvLoader(t *testing.T) {
	k1 := randomKeyB64(t)
	k2 := randomKeyB64(t)
	hmacKey := randomKeyHex(t)

	t.Setenv("TESTPII_CRYPTO_KEYS", "1:"+k1+",2:"+k2)
	t.Setenv("TESTPII_CRYPTO_ACTIVE_VERSION", "2")
	t.Setenv("TESTPII_CRYPTO_HMAC_KEY", hmacKey)

	cfg, ok, err := wicrypto.LoadConfigFromEnv("TESTPII")
	if err != nil || !ok {
		t.Fatalf("LoadConfigFromEnv: ok=%v err=%v", ok, err)
	}
	kr, err := wicrypto.NewKeyring(cfg)
	if err != nil {
		t.Fatal(err)
	}

	idx1 := kr.BlindIndex("users.email", wicrypto.NormalizeEmailForIndex("  Alice@Example.COM "))
	idx2 := kr.BlindIndex("users.email", wicrypto.NormalizeEmailForIndex("alice@example.com"))
	idxOtherDomain := kr.BlindIndex("oauth.sub", "alice@example.com")
	if idx1 == "" || idx1 != idx2 {
		t.Fatalf("expected deterministic normalized blind index, got %q vs %q", idx1, idx2)
	}
	if idx1 == idxOtherDomain {
		t.Fatal("expected domain separation in blind index")
	}
}

func TestCryptoErrorPathsAndSingleKeyEnv(t *testing.T) {
	k1 := randomKeyB64(t)
	t.Setenv("SINGLE_CRYPTO_KEY", k1)
	cfg, ok, err := wicrypto.LoadConfigFromEnv("SINGLE")
	if err != nil || !ok || cfg.ActiveVersion != 1 {
		t.Fatalf("LoadConfigFromEnv single: ok=%v cfg=%+v err=%v", ok, cfg, err)
	}
	if _, ok, err := wicrypto.LoadConfigFromEnv("UNSET_PREFIX_XYZ"); err != nil || ok {
		t.Fatalf("expected (false, nil) for unset env, got ok=%v err=%v", ok, err)
	}
	t.Setenv("BADVER_CRYPTO_KEY", k1)
	t.Setenv("BADVER_CRYPTO_ACTIVE_VERSION", "0")
	if _, _, err := wicrypto.LoadConfigFromEnv("BADVER"); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for bad version, got %v", err)
	}

	if _, err := wicrypto.ParseKeysEnv("badformat"); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for ParseKeysEnv, got %v", err)
	}
	if _, err := wicrypto.ParseKeysEnv("0:abc"); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for zero version, got %v", err)
	}
	if _, err := wicrypto.ParseKeysEnv("1:"); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for empty key, got %v", err)
	}
	if _, err := wicrypto.ParseKeysEnv(" , "); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for empty keys, got %v", err)
	}

	if _, err := wicrypto.NewKeyring(wicrypto.Config{}); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for empty Config, got %v", err)
	}
	if _, err := wicrypto.NewKeyring(wicrypto.Config{ActiveVersion: 0, Keys: map[int]string{1: k1}}); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for ActiveVersion 0, got %v", err)
	}
	if _, err := wicrypto.NewKeyring(wicrypto.Config{ActiveVersion: 1, Keys: map[int]string{1: "short"}}); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for short key, got %v", err)
	}
	if _, err := wicrypto.NewKeyring(wicrypto.Config{ActiveVersion: 2, Keys: map[int]string{1: k1}}); !errors.Is(err, wicrypto.ErrUnknownKeyVersion) {
		t.Fatalf("expected ErrUnknownKeyVersion, got %v", err)
	}
	if _, err := wicrypto.NewKeyring(wicrypto.Config{ActiveVersion: 1, Keys: map[int]string{1: k1}, HMACKey: "bad"}); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for bad HMACKey, got %v", err)
	}

	var nilKr *wicrypto.Keyring
	if nilKr.ActiveVersion() != 0 || nilKr.BlindIndex("d", "v") != "" {
		t.Fatal("expected zero values for nil keyring")
	}
	if _, err := nilKr.EncryptString("hi", ""); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey on nil EncryptString, got %v", err)
	}
	if _, err := nilKr.DecryptString("enc:v1:abc", ""); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey on nil DecryptString, got %v", err)
	}

	kr, err := wicrypto.NewKeyring(wicrypto.Config{ActiveVersion: 1, Keys: map[int]string{1: k1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"plain", "enc:v1", "enc:v0:abc", "enc:v1:!!!"} {
		if _, err := kr.DecryptString(bad, ""); !errors.Is(err, wicrypto.ErrInvalidCiphertext) {
			t.Fatalf("expected ErrInvalidCiphertext for %q, got %v", bad, err)
		}
	}
	if _, err := kr.WrapDEK([]byte("short"), nil); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for short DEK, got %v", err)
	}
	if _, err := wicrypto.EncryptWithKey([]byte("short"), []byte("x"), nil); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for short EncryptWithKey, got %v", err)
	}
	if _, err := wicrypto.DecryptWithKey(make([]byte, 32), []byte("short"), nil); !errors.Is(err, wicrypto.ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for short sealed, got %v", err)
	}
}
