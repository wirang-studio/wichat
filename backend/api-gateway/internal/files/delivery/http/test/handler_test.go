package http_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mio "github.com/minio/minio-go/v7"
	filesdelivery "github.com/wichat/wichat/backend/api-gateway/internal/files/delivery/http"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	"github.com/wichat/wichat/backend/wi-shared/infra/minio"
	userv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/user/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeVerifier struct {
	me func(ctx context.Context, in *userv1.MeRequest) (*userv1.MeResponse, error)
}

func (f fakeVerifier) Me(ctx context.Context, in *userv1.MeRequest) (*userv1.MeResponse, error) {
	if f.me != nil {
		return f.me(ctx, in)
	}
	if in.GetAccessToken() == "good-token" {
		return &userv1.MeResponse{User: &userv1.User{Id: "u1"}}, nil
	}
	return nil, status.Error(codes.Unauthenticated, "auth.unauthorized")
}

type fakeObjects struct {
	get func(ctx context.Context, key string) (minio.Object, error)
}

func (f fakeObjects) Get(ctx context.Context, key string) (minio.Object, error) {
	if f.get != nil {
		return f.get(ctx, key)
	}
	body := "fake-bytes"
	return minio.Object{
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentType:   "image/png",
		ContentLength: int64(len(body)),
	}, nil
}

func (fakeObjects) Upload(context.Context, string, string, io.Reader, int64) error {
	return nil
}

func (fakeObjects) UploadMany(context.Context, []minio.Upload) error { return nil }
func (fakeObjects) Copy(context.Context, string, string) error       { return nil }
func (fakeObjects) Delete(context.Context, string) error             { return nil }
func (fakeObjects) DeletePrefix(context.Context, string) error       { return nil }
func (fakeObjects) PublicURL(key string) string                      { return "/files/wichat-public/" + key }

func testFilesHandler(objects minio.Client) filesdelivery.Handler {
	return filesdelivery.NewHandler(fakeVerifier{}, objects, "wichat-public",
		logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}))
}

func TestServeFilePublicKey(t *testing.T) {
	t.Parallel()

	h := testFilesHandler(fakeObjects{})

	req := httptest.NewRequest(http.MethodGet, "/files/wichat-public/users/u1/avatar.png", nil)
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "users/u1/avatar.png")
	rec := httptest.NewRecorder()
	h.ServeFile(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "fake-bytes" {
		t.Fatalf("body %q", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content-type %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=86400" {
		t.Fatalf("cache-control %q", got)
	}
}

func TestServeFileRejectsOtherBucketsAndTraversal(t *testing.T) {
	t.Parallel()

	h := testFilesHandler(fakeObjects{})

	for _, tc := range []struct {
		name   string
		bucket string
		key    string
	}{
		{name: "other bucket", bucket: "private-bucket", key: "users/u1/avatar.png"},
		{name: "traversal", bucket: "wichat-public", key: "../secret"},
		{name: "empty segment", bucket: "wichat-public", key: "users//avatar.png"},
		{name: "empty key", bucket: "wichat-public", key: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/files/"+tc.bucket+"/"+tc.key, nil)
			req.SetPathValue("bucket", tc.bucket)
			req.SetPathValue("key", tc.key)
			rec := httptest.NewRecorder()
			h.ServeFile(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status %d, want 404", rec.Code)
			}
		})
	}
}

func TestServeFilePrivateKeyRequiresVerifiedToken(t *testing.T) {
	t.Parallel()

	h := testFilesHandler(fakeObjects{})

	// No token -> 401, MinIO never read.
	req := httptest.NewRequest(http.MethodGet, "/files/wichat-public/private/doc.pdf", nil)
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "private/doc.pdf")
	rec := httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", rec.Code)
	}

	// Bad token -> 401.
	req = httptest.NewRequest(http.MethodGet, "/files/wichat-public/private/doc.pdf", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "private/doc.pdf")
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token: status %d, want 401", rec.Code)
	}

	// Good token -> 200, private cache headers.
	req = httptest.NewRequest(http.MethodGet, "/files/wichat-public/private/doc.pdf", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "private/doc.pdf")
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("good token: status %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("cache-control %q", got)
	}

	// Channel attachments must also require auth and never be public-cached.
	req = httptest.NewRequest(http.MethodGet, "/files/wichat-public/channels/c1/attachments/a1/secret.pdf", nil)
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "channels/c1/attachments/a1/secret.pdf")
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("channel attachment without token: status %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/files/wichat-public/channels/c1/attachments/a1/secret.pdf", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "channels/c1/attachments/a1/secret.pdf")
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("channel attachment with token: status %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("channel attachment cache-control %q", got)
	}
}

func TestServeFileMissingAndDisabled(t *testing.T) {
	t.Parallel()

	log := logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"})

	// Missing object -> 404.
	missing := fakeObjects{get: func(context.Context, string) (minio.Object, error) {
		return minio.Object{}, mio.ErrorResponse{Code: "NoSuchKey"}
	}}
	h := filesdelivery.NewHandler(fakeVerifier{}, missing, "wichat-public", log)
	req := httptest.NewRequest(http.MethodGet, "/files/wichat-public/users/u1/avatar.png", nil)
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "users/u1/avatar.png")
	rec := httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing: status %d, want 404", rec.Code)
	}

	// Disabled object storage -> 503.
	disabled := fakeObjects{get: func(context.Context, string) (minio.Object, error) {
		return minio.Object{}, minio.ErrDisabled
	}}
	h = filesdelivery.NewHandler(fakeVerifier{}, disabled, "wichat-public", log)
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled: status %d, want 503", rec.Code)
	}

	// Nil client -> 503.
	h = filesdelivery.NewHandler(fakeVerifier{}, nil, "wichat-public", log)
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil client: status %d, want 503", rec.Code)
	}

	// Empty bucket (MinIO unconfigured) -> 503, not 404.
	h = filesdelivery.NewHandler(fakeVerifier{}, fakeObjects{}, "", log)
	rec = httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("empty bucket: status %d, want 503", rec.Code)
	}
}

func TestServeFileHeadReturnsHeadersOnly(t *testing.T) {
	t.Parallel()

	h := testFilesHandler(fakeObjects{})

	req := httptest.NewRequest(http.MethodHead, "/files/wichat-public/users/u1/avatar.png", nil)
	req.SetPathValue("bucket", "wichat-public")
	req.SetPathValue("key", "users/u1/avatar.png")
	rec := httptest.NewRecorder()
	h.ServeFile(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("HEAD body must be empty, got %d bytes", rec.Body.Len())
	}
	if got := rec.Header().Get("Content-Length"); got != "10" {
		t.Fatalf("content-length %q", got)
	}
}
