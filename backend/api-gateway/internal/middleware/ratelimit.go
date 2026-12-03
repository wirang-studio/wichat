package middleware

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wichat/wichat/backend/wi-shared/exception"
	responsehttp "github.com/wichat/wichat/backend/wi-shared/response/http"
)

// Limiter is a fixed-window counter kept in this process.
// ponytail: one gateway process only; move the buckets to Redis when the gateway is scaled out.
type Limiter struct {
	limit     int
	window    time.Duration
	mu        sync.Mutex
	hits      map[string][]time.Time
	lastPrune time.Time
	now       func() time.Time
}

// NewLimiter allows limit events per key inside window.
func NewLimiter(limit int, window time.Duration) *Limiter {
	nowFn := time.Now
	return &Limiter{
		limit:     limit,
		window:    window,
		hits:      map[string][]time.Time{},
		lastPrune: nowFn(),
		now:       nowFn,
	}
}

// Allow reports whether key may proceed and records the hit when it may.
func (l *Limiter) Allow(key string) bool {
	if l == nil || l.limit <= 0 {
		return true
	}

	now := l.now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastPrune) >= l.window {
		l.prune(cutoff)
		l.lastPrune = now
	}

	kept := l.hits[key][:0]
	for _, ts := range l.hits[key] {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) == 0 {
		delete(l.hits, key)
	} else if cap(kept) > l.limit*2 && len(kept) <= l.limit {
		shrunk := make([]time.Time, len(kept))
		copy(shrunk, kept)
		kept = shrunk
	}
	if len(kept) >= l.limit {
		l.hits[key] = kept

		return false
	}

	l.hits[key] = append(kept, now)

	return true
}

func (l *Limiter) prune(cutoff time.Time) {
	for key, series := range l.hits {
		fresh := false
		for _, ts := range series {
			if ts.After(cutoff) {
				fresh = true
				break
			}
		}
		if !fresh {
			delete(l.hits, key)
		}
	}
}

// Wrap rejects requests over the limit with error.rate_limited keyed by ClientIP.
func (l *Limiter) Wrap(next http.Handler) http.Handler {
	return l.WrapKey(ClientIP, next)
}

// WrapKey rejects requests over the limit with error.rate_limited using keyFn.
func (l *Limiter) WrapKey(keyFn func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := ""
		if keyFn != nil {
			key = keyFn(r)
		}
		if key == "" {
			key = ClientIP(r)
		}
		if !l.Allow(key) {
			if retryAfter := int(math.Ceil(l.window.Seconds())); retryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			}
			responsehttp.WriteError(w, r, exception.RateLimited(exception.MsgRateLimited, nil))

			return
		}

		next.ServeHTTP(w, r)
	})
}

// BearerUserKey extracts a stable per-user rate-limit key from the Bearer JWT sub claim,
// falling back to a token hash or ClientIP when no JWT sub is present.
func BearerUserKey(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		token := strings.TrimSpace(auth[7:])
		if parts := strings.Split(token, "."); len(parts) == 3 {
			if raw, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
				var claims struct {
					Sub string `json:"sub"`
				}
				if err := json.Unmarshal(raw, &claims); err == nil && strings.TrimSpace(claims.Sub) != "" {
					return "user:" + strings.TrimSpace(claims.Sub)
				}
			}
		}
		if token != "" {
			sum := sha256.Sum256([]byte(token))
			return "tok:" + hex.EncodeToString(sum[:8])
		}
	}
	return "ip:" + ClientIP(r)
}
