package repository_test

import (
	"bytes"
	"testing"

	"github.com/wichat/wichat/backend/ms-chat/internal/message/repository"
	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
)

func TestNewPgRepository(t *testing.T) {
	repo := repository.NewPgRepository(nil, nil, nil)
	if repo == nil {
		t.Fatal("expected non-nil PgRepository")
	}
}

func TestMessageAndAttachmentEncryptionHelpers(t *testing.T) {
	t.Parallel()

	kr, err := wicrypto.NewKeyring(wicrypto.Config{
		ActiveVersion: 1,
		Keys:          map[int]string{1: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo := repository.NewPgRepositoryWithKeyring(nil, nil, nil, kr); repo == nil {
		t.Fatal("expected non-nil PgRepository with keyring")
	}
	if mRepo := repository.NewMinioRepositoryWithKeyring(nil, kr); mRepo == nil {
		t.Fatal("expected non-nil MinioRepository with keyring")
	}

	plain := []byte("confidential attachment payload")
	sealed, err := repository.EncryptAttachmentPayload(kr, "c1", "a1", plain)
	if err != nil {
		t.Fatalf("EncryptAttachmentPayload: %v", err)
	}
	if bytes.Equal(sealed, plain) {
		t.Fatal("expected encrypted attachment payload to differ from plaintext")
	}
	opened, err := repository.DecryptAttachmentPayload(kr, "c1", "a1", sealed)
	if err != nil {
		t.Fatalf("DecryptAttachmentPayload: %v", err)
	}
	if !bytes.Equal(opened, plain) {
		t.Fatalf("decrypted payload mismatch: got %q", opened)
	}

	// Legacy unencrypted bytes pass through cleanly.
	legacy, err := repository.DecryptAttachmentPayload(kr, "c1", "a1", plain)
	if err != nil || !bytes.Equal(legacy, plain) {
		t.Fatalf("expected legacy plaintext passthrough, got %q err=%v", legacy, err)
	}
}
