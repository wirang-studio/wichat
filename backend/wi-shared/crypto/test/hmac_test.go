package crypto_test

import (
	"testing"

	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
)

func TestBlindIndexAndNormalize(t *testing.T) {
	t.Parallel()

	var nilKr *wicrypto.Keyring
	if nilKr.BlindIndex("d", "v") != "" {
		t.Fatal("expected empty blind index for nil keyring")
	}

	kr, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 1,
		Keys:          map[int]string{1: randomKeyB64(t)},
		HMACKey:       randomKeyHex(t),
	})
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
