package http

import (
	"net/http"
	"time"

	"github.com/wichat/wichat/backend/api-gateway/internal/middleware"
)

// Register mounts the MinIO file proxy on mux.
//
//	GET /files/{bucket}/{key...} -> internal MinIO (minio:9000), never
//	exposed directly. The bucket segment must equal the configured
//	MINIO_BUCKET (wichat-public), so MINIO_PUBLIC_BASE_URL
//	https://wichat.my.id/files/wichat-public resolves here. Keys under the
//	public prefixes (users/, groups/, channels/) need no token; every other
//	key requires a bearer token verified against ms-user first.
func Register(mux *http.ServeMux, h Handler) {
	limit := middleware.NewLimiter(1200, time.Hour)
	mux.Handle("GET /files/{bucket}/{key...}", limit.Wrap(http.HandlerFunc(h.ServeFile)))
}
