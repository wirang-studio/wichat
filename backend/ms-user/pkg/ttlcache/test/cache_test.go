package ttlcache_test

import (
	"testing"
	"time"

	"github.com/wichat/wichat/backend/ms-user/pkg/ttlcache"
)

func TestCacheGetSetExpireAndInvalidate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	c := ttlcache.NewWithClock[string, int](func() time.Time { return now })

	c.Set("k1", 42, 10*time.Second)
	if v, ok := c.Get("k1"); !ok || v != 42 {
		t.Fatalf("expected (42, true), got (%d, %v)", v, ok)
	}

	c.Delete("k1")
	if _, ok := c.Get("k1"); ok {
		t.Fatal("expected cache miss after Delete")
	}

	c.Set("k2", 99, 5*time.Second)
	now = now.Add(6 * time.Second)
	if _, ok := c.Get("k2"); ok {
		t.Fatal("expected cache miss after TTL expiry")
	}

	c.Set("k3", 7, 10*time.Second)
	c.Clear()
	if _, ok := c.Get("k3"); ok {
		t.Fatal("expected cache miss after Clear")
	}
}
