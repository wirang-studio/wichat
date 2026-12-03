package repository

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"

	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
	"github.com/wichat/wichat/backend/wi-shared/infra/minio"
)

const attachmentEnvelopePrefix = "WENC1:"

// MinioRepository persists channel message attachments in object storage.
type MinioRepository interface {
	PutChannelAttachment(ctx context.Context, channelID, attachmentID, filename, contentType string, body io.Reader, size int64) (publicURL string, err error)
	DeleteChannelAttachment(ctx context.Context, objectKey string) error
}

type minioRepository struct {
	client minio.Client
	kr     *wicrypto.Keyring
}

// NewMinioRepository uploads channel attachments via the shared MinIO client.
func NewMinioRepository(client minio.Client) MinioRepository {
	return minioRepository{client: client}
}

// NewMinioRepositoryWithKeyring uploads channel attachments with envelope encryption (DEK wrapped by KEK).
func NewMinioRepositoryWithKeyring(client minio.Client, kr *wicrypto.Keyring) MinioRepository {
	return minioRepository{client: client, kr: kr}
}

func (r minioRepository) PutChannelAttachment(
	ctx context.Context,
	channelID, attachmentID, filename, contentType string,
	body io.Reader,
	size int64,
) (string, error) {
	key := ChannelAttachmentObjectKey(channelID, attachmentID, filename)
	uploadBody := body
	uploadSize := size
	if r.kr != nil {
		plain, err := io.ReadAll(body)
		if err != nil {
			return "", err
		}
		sealed, err := EncryptAttachmentPayload(r.kr, channelID, attachmentID, plain)
		if err != nil {
			return "", err
		}
		uploadBody = bytes.NewReader(sealed)
		uploadSize = int64(len(sealed))
	}
	if err := r.client.Upload(ctx, key, contentType, uploadBody, uploadSize); err != nil {
		return "", err
	}

	return r.client.PublicURL(key), nil
}

// EncryptAttachmentPayload seals attachment bytes with a fresh per-object DEK wrapped by kr.
func EncryptAttachmentPayload(kr *wicrypto.Keyring, channelID, attachmentID string, plain []byte) ([]byte, error) {
	if kr == nil {
		return plain, nil
	}
	dek, err := wicrypto.GenerateDEK()
	if err != nil {
		return nil, err
	}
	aad := []byte("att:" + channelID + ":" + attachmentID)
	wrapped, err := kr.WrapDEK(dek, aad)
	if err != nil {
		return nil, err
	}
	sealed, err := wicrypto.EncryptWithKey(dek, plain, aad)
	if err != nil {
		return nil, err
	}
	header := []byte(attachmentEnvelopePrefix + wrapped + "\n")
	out := make([]byte, 0, len(header)+len(sealed))
	out = append(out, header...)
	out = append(out, sealed...)
	return out, nil
}

// DecryptAttachmentPayload opens an envelope-encrypted attachment payload (or passes legacy plaintext through).
func DecryptAttachmentPayload(kr *wicrypto.Keyring, channelID, attachmentID string, data []byte) ([]byte, error) {
	if kr == nil || !bytes.HasPrefix(data, []byte(attachmentEnvelopePrefix)) {
		return data, nil
	}
	nl := bytes.IndexByte(data, '\n')
	if nl <= len(attachmentEnvelopePrefix) {
		return nil, fmt.Errorf("attachment: malformed encryption header")
	}
	wrapped := string(data[len(attachmentEnvelopePrefix):nl])
	sealed := data[nl+1:]
	aad := []byte("att:" + channelID + ":" + attachmentID)
	dek, err := kr.UnwrapDEK(wrapped, aad)
	if err != nil {
		return nil, err
	}
	return wicrypto.DecryptWithKey(dek, sealed, aad)
}

func (r minioRepository) DeleteChannelAttachment(ctx context.Context, objectKey string) error {
	if r.client == nil || strings.TrimSpace(objectKey) == "" {
		return nil
	}
	return r.client.Delete(ctx, objectKey)
}

// ChannelAttachmentObjectKey builds the canonical MinIO object key for a channel attachment.
func ChannelAttachmentObjectKey(channelID, attachmentID, filename string) string {
	cleanName := path.Base(strings.ReplaceAll(strings.TrimSpace(filename), "\\", "/"))
	if cleanName == "" || cleanName == "." || cleanName == ".." || cleanName == "/" {
		cleanName = "file"
	}

	return "channels/" + channelID + "/attachments/" + attachmentID + "/" + cleanName
}
