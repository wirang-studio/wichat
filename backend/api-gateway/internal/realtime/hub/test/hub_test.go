package hub_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
)

func TestDeliver_noSubscribers_noPanic(t *testing.T) {
	h := hub.New()
	_ = h.Deliver("aaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbb", []byte(`{"type":"message.created"}`))
}

func TestSubscribe_resubscribeSameChannel_doesNotDropActiveSubscriber(t *testing.T) {
	h := hub.New()
	const groupID = "aaaaaaaaaaaaaaaaaaaaaaaa"
	const channelID = "bbbbbbbbbbbbbbbbbbbbbbbb"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		h.BindConn(conn)
		defer func() {
			h.UnbindConn(conn)
			_ = conn.Close(websocket.StatusNormalClosure, "")
		}()

		ctx1, cancel1 := context.WithCancel(r.Context())
		go h.Subscribe(ctx1, conn, groupID, channelID)

		// Yield briefly so ctx1 registers, then cancel ctx1 and immediately resubscribe.
		time.Sleep(10 * time.Millisecond)
		cancel1()
		ctx2, cancel2 := context.WithCancel(r.Context())
		defer cancel2()
		go h.Subscribe(ctx2, conn, groupID, channelID)

		// Give both goroutines a moment to settle, then deliver a message.
		time.Sleep(25 * time.Millisecond)
		if err := h.Deliver(groupID, channelID, []byte(`{"type":"message.created","id":"m1"}`)); err != nil {
			t.Errorf("deliver: %v", err)
		}

		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	clientConn, resp, err := websocket.Dial(ctx, wsURL, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = clientConn.Close(websocket.StatusNormalClosure, "") }()

	_, msg, err := clientConn.Read(ctx)
	if err != nil {
		t.Fatalf("expected delivered message after resubscribe, got read err: %v", err)
	}
	if !strings.Contains(string(msg), `"message.created"`) {
		t.Fatalf("unexpected payload: %s", string(msg))
	}
}

func TestDeliverGroupFiltered_respectsAllowedUsers(t *testing.T) {
	h := hub.New()
	const groupID = "aaaaaaaaaaaaaaaaaaaaaaaa"

	dialAndSubscribe := func(userID string) (*websocket.Conn, func()) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				t.Errorf("accept: %v", err)
				return
			}
			h.BindConn(conn)
			if userID != "" {
				h.SetConnUser(conn, userID)
			}
			defer func() {
				h.UnbindConn(conn)
				_ = conn.Close(websocket.StatusNormalClosure, "")
			}()
			h.SubscribeGroup(r.Context(), conn, groupID)
		}))
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
		c, resp, err := websocket.Dial(ctx, wsURL, nil)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			cancel()
			srv.Close()
			t.Fatalf("dial: %v", err)
		}
		return c, func() {
			_ = c.Close(websocket.StatusNormalClosure, "")
			cancel()
			srv.Close()
		}
	}

	allowedConn, closeAllowed := dialAndSubscribe("user-allowed")
	defer closeAllowed()
	blockedConn, closeBlocked := dialAndSubscribe("user-blocked")
	defer closeBlocked()
	anonConn, closeAnon := dialAndSubscribe("")
	defer closeAnon()

	time.Sleep(30 * time.Millisecond)

	payload := []byte(`{"type":"channel.activity","channel_id":"c1"}`)
	if err := h.DeliverGroupFiltered(groupID, map[string]struct{}{"user-allowed": {}}, payload); err != nil {
		t.Fatalf("deliver group filtered: %v", err)
	}

	readCtx, readCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer readCancel()
	_, msg, err := allowedConn.Read(readCtx)
	if err != nil {
		t.Fatalf("expected allowed conn to receive message, got %v", err)
	}
	if !strings.Contains(string(msg), `"channel.activity"`) {
		t.Fatalf("unexpected payload: %s", string(msg))
	}

	for name, c := range map[string]*websocket.Conn{"blocked": blockedConn, "anon": anonConn} {
		shortCtx, shortCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		_, _, err := c.Read(shortCtx)
		shortCancel()
		if err == nil {
			t.Fatalf("expected %s conn NOT to receive filtered group payload", name)
		}
	}
}

func TestHubRevokeUserGroupAndChannel(t *testing.T) {
	t.Parallel()

	const (
		groupID   = "gggggggggggggggggggggggg"
		channelID = "cccccccccccccccccccccccc"
	)

	h := hub.New()

	dial := func(userID string) (*websocket.Conn, func()) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			h.BindConn(conn)
			if userID != "" {
				h.SetConnUser(conn, userID)
			}
			defer func() {
				h.UnbindConn(conn)
				_ = conn.Close(websocket.StatusNormalClosure, "")
			}()
			go h.Subscribe(r.Context(), conn, groupID, channelID)
			h.SubscribeGroup(r.Context(), conn, groupID)
		}))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
		c, resp, err := websocket.Dial(ctx, wsURL, nil)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			cancel()
			srv.Close()
			t.Fatalf("dial: %v", err)
		}
		return c, func() {
			_ = c.Close(websocket.StatusNormalClosure, "")
			cancel()
			srv.Close()
		}
	}

	userAConn, closeA := dial("user-a")
	defer closeA()
	userBConn, closeB := dial("user-b")
	defer closeB()

	time.Sleep(30 * time.Millisecond)

	// Revoke user-a from the group: user-a stops receiving both channel and group frames.
	h.RevokeUserGroup(groupID, "user-a")

	_ = h.Deliver(groupID, channelID, []byte(`{"type":"message.created"}`))
	_ = h.DeliverGroup(groupID, []byte(`{"type":"presence.updated"}`))

	readCtx, readCancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer readCancel()
	for i := 0; i < 2; i++ {
		if _, _, err := userBConn.Read(readCtx); err != nil {
			t.Fatalf("userB read %d: %v", i, err)
		}
	}
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer shortCancel()
	if _, msg, err := userAConn.Read(shortCtx); err == nil {
		t.Fatalf("expected userA NOT to receive after RevokeUserGroup, got %s", string(msg))
	}

	// Revoke user-b from channelID only: user-b stops receiving channel frames, keeps group frames.
	h.RevokeUserChannel(groupID, channelID, "user-b")
	_ = h.Deliver(groupID, channelID, []byte(`{"type":"message.created"}`))
	shortCtx2, shortCancel2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer shortCancel2()
	if _, msg, err := userBConn.Read(shortCtx2); err == nil {
		t.Fatalf("expected userB NOT to receive channel frame after RevokeUserChannel, got %s", string(msg))
	}
}

func TestHubSlowConsumerEvictedWithoutBlocking(t *testing.T) {
	t.Parallel()

	const (
		groupID   = "gggggggggggggggggggggggg"
		channelID = "cccccccccccccccccccccccc"
	)

	h := hub.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		h.BindConn(conn)
		defer func() {
			h.UnbindConn(conn)
			_ = conn.Close(websocket.StatusNormalClosure, "")
		}()
		h.Subscribe(r.Context(), conn, groupID, channelID)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, resp, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = c.Close(websocket.StatusNormalClosure, "") }()

	time.Sleep(30 * time.Millisecond)

	start := time.Now()
	payload := []byte(`{"type":"message.created","body":"spam"}`)
	for i := 0; i < 400; i++ {
		_ = h.Deliver(groupID, channelID, payload)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("Deliver blocked on slow consumer: took %s", elapsed)
	}
}
