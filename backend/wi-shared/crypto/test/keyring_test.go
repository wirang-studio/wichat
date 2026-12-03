package crypto_test

import (
	"errors"
	"testing"

	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
)

func TestKeyringConfigAndEnvLoader(t *testing.T) {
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
	if _, err := wicrypto.NewKeyring(cfg); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SINGLE_CRYPTO_KEY", k1)
	singleCfg, ok, err := wicrypto.LoadConfigFromEnv("SINGLE")
	if err != nil || !ok || singleCfg.ActiveVersion != 1 {
		t.Fatalf("LoadConfigFromEnv single: ok=%v cfg=%+v err=%v", ok, singleCfg, err)
	}
	if _, ok, err := wicrypto.LoadConfigFromEnv("UNSET_PREFIX_XYZ"); err != nil || ok {
		t.Fatalf("expected (false, nil) for unset env, got ok=%v err=%v", ok, err)
	}
	t.Setenv("BADVER_CRYPTO_KEY", k1)
	t.Setenv("BADVER_CRYPTO_ACTIVE_VERSION", "0")
	if _, _, err := wicrypto.LoadConfigFromEnv("BADVER"); !errors.Is(err, wicrypto.ErrInvalidKey) {
		t.Fatalf("expected ErrInvalidKey for bad version, got %v", err)
	}

	for _, bad := range []string{"badformat", "0:abc", "1:", " , "} {
		if _, err := wicrypto.ParseKeysEnv(bad); !errors.Is(err, wicrypto.ErrInvalidKey) {
			t.Fatalf("expected ErrInvalidKey for %q, got %v", bad, err)
		}
	}

	var nilKr *wicrypto.Keyring
	if nilKr.ActiveVersion() != 0 {
		t.Fatal("expected 0 active version for nil keyring")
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
}
