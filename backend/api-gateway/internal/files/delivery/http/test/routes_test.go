package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	filesdelivery "github.com/wichat/wichat/backend/api-gateway/internal/files/delivery/http"
)

func TestFilesRoutes(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	filesdelivery.Register(mux, testFilesHandler(fakeObjects{}))

	// Public file through the real mux (bucket + {key...} wildcard).
	req := httptest.NewRequest(http.MethodGet, "/files/wichat-public/users/u1/avatar.png", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("public file: status %d: %s", rec.Code, rec.Body.String())
	}

	// Private file without a token -> 401 through the mux.
	req = httptest.NewRequest(http.MethodGet, "/files/wichat-public/private/doc.pdf", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("private file: status %d, want 401", rec.Code)
	}

	// Unknown path -> 404.
	req = httptest.NewRequest(http.MethodGet, "/files", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown path: status %d, want 404", rec.Code)
	}

	// POST is not served by the files route.
	req = httptest.NewRequest(http.MethodPost, "/files/wichat-public/users/u1/avatar.png", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: status %d, want 405", rec.Code)
	}
}
