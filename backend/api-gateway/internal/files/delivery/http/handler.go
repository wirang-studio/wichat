package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	mio "github.com/minio/minio-go/v7"
	authHttp "github.com/wichat/wichat/backend/api-gateway/pkg/auth-http"
	"github.com/wichat/wichat/backend/wi-shared/exception"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	"github.com/wichat/wichat/backend/wi-shared/infra/minio"
	userv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/user/v1"
)

// TokenVerifier verifies a bearer access token against ms-user. The gateway
// holds no JWT secret, so verification is the ms-user Auth.Me RPC — the
// same check the /api/v1/auth/me endpoint performs.
type TokenVerifier interface {
	Me(ctx context.Context, in *userv1.MeRequest) (*userv1.MeResponse, error)
}

// Handler serves objects from the configured MinIO bucket at
// GET /files/{bucket}/{key...}.
type Handler interface {
	ServeFile(w http.ResponseWriter, r *http.Request)
}

type handler struct {
	verifier TokenVerifier
	objects  minio.Client
	bucket   string
	log      logger.Logger
}

// NewHandler wires the files proxy. A nil objects client (or a disabled
// minio.Client, from an empty MINIO_ENDPOINT) serves 503 for every file.
func NewHandler(verifier TokenVerifier, objects minio.Client, bucket string, log logger.Logger) Handler {
	return handler{verifier: verifier, objects: objects, bucket: strings.TrimSpace(bucket), log: log}
}

// publicKeyPrefixes are the object prefixes ms-user and ms-chat publish as
// public assets (avatars, group icons/banners, channel attachments — all
// returned to clients as MINIO_PUBLIC_BASE_URL links). They are served
// without a token, matching the bucket's public-read policy. Any other key
// in the bucket is private and requires a verified bearer token.
var publicKeyPrefixes = []string{"users/", "groups/", "channels/"}

func isPublicKey(key string) bool {
	for _, prefix := range publicKeyPrefixes {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// cleanKey validates a {key...} path value: no empty key, no traversal.
func cleanKey(raw string) (string, bool) {
	key := strings.TrimPrefix(raw, "/")
	if key == "" || strings.Contains(key, "\\") {
		return "", false
	}
	for _, part := range strings.Split(key, "/") {
		if part == ".." || part == "" {
			return "", false
		}
	}
	return key, true
}

func (h handler) ServeFile(w http.ResponseWriter, r *http.Request) {
	// No bucket configured (or no client): object storage is disabled, so
	// the proxy is unavailable — 503, not 404. (Production always sets
	// MINIO_BUCKET=wichat-public.)
	if h.bucket == "" || h.objects == nil {
		authHttp.WriteOutbound(w, r, h.log, exception.Unavailable(exception.MsgUnavailable, nil))
		return
	}

	// Only the configured bucket is ever served; other bucket names 404
	// so the proxy cannot be used to probe buckets the gateway does not own.
	if r.PathValue("bucket") != h.bucket {
		http.NotFound(w, r)
		return
	}

	key, ok := cleanKey(r.PathValue("key"))
	if !ok {
		http.NotFound(w, r)
		return
	}

	if !isPublicKey(key) {
		if !h.verifyToken(w, r) {
			return
		}
	}

	obj, err := h.objects.Get(r.Context(), key)
	if err != nil {
		h.writeGetError(w, r, err)
		return
	}
	defer func() { _ = obj.Body.Close() }()

	contentType := strings.TrimSpace(obj.ContentType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	if obj.ContentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(obj.ContentLength, 10))
	}
	w.Header().Set("Content-Disposition", "inline")
	if isPublicKey(key) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	} else {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(w, obj.Body); err != nil {
		h.log.Error("files proxy copy", "key", key, "err", err)
	}
}

// verifyToken checks the bearer token with ms-user before a private file
// is read from MinIO. Missing token is 401; a failed Me call is mapped by
// WriteOutbound (Unauthenticated -> 401, Unavailable -> 503).
func (h handler) verifyToken(w http.ResponseWriter, r *http.Request) bool {
	token := authHttp.Bearer(r)
	if token == "" {
		authHttp.WriteOutbound(w, r, h.log, exception.Unauthenticated(exception.MsgUnauthorized, nil))
		return false
	}
	if h.verifier == nil {
		authHttp.WriteOutbound(w, r, h.log, exception.Unavailable(exception.MsgUnavailable, nil))
		return false
	}
	if _, err := h.verifier.Me(r.Context(), &userv1.MeRequest{AccessToken: token}); err != nil {
		authHttp.WriteOutbound(w, r, h.log, err)
		return false
	}
	return true
}

func (h handler) writeGetError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, minio.ErrDisabled) {
		authHttp.WriteOutbound(w, r, h.log, exception.Unavailable(exception.MsgUnavailable, nil))
		return
	}
	if mio.ToErrorResponse(err).Code == "NoSuchKey" {
		http.NotFound(w, r)
		return
	}
	authHttp.WriteOutbound(w, r, h.log, exception.Internal(err))
}
