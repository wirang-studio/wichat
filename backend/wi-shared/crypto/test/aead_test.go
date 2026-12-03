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

	if _, err := krV1.DecryptString(ctV1, "users.email:u2"); !errors.Is(err, wicrypto.ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for wrong AAD, got %v", err)
	}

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

	legacy, wasEnc, err := krV2.DecryptOrPlaintext("legacy@example.com", "users.email:u1")
	if err != nil || wasEnc || legacy != "legacy@example.com" {
		t.Fatalf("DecryptOrPlaintext legacy: plain=%q wasEnc=%v err=%v", legacy, wasEnc, err)
	}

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

func TestAEADErrorPaths(t *testing.T) {
	t.Parallel()

	k1 := randomKeyB64(t)
	var nilKr *wicrypto.Keyring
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
