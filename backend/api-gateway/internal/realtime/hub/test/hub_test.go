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
