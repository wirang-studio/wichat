package consumers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/wichat/wichat/backend/api-gateway/internal/kafka/consumers"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	"github.com/wichat/wichat/backend/wi-shared/realtime"
)

type stubConsumer struct {
	msgs chan wikafka.Incoming

	mu        sync.Mutex
	committed []wikafka.Incoming
}

func (s *stubConsumer) Read(ctx context.Context) (wikafka.Incoming, error) {
	select {
	case <-ctx.Done():
		return wikafka.Incoming{}, ctx.Err()
	case msg, ok := <-s.msgs:
		if !ok {
			return wikafka.Incoming{}, context.Canceled
		}
		return msg, nil
	}
}

func (s *stubConsumer) Commit(_ context.Context, msg wikafka.Incoming) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.committed = append(s.committed, msg)
	return nil
}

func (s *stubConsumer) Close() error { return nil }

func dialHubClient(
	t *testing.T,
	h *hub.Hub,
	groupID string,
	channelID string,
) (*websocket.Conn, func()) {
	t.Helper()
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

		ctx := r.Context()
		if channelID != "" {
			go h.Subscribe(ctx, conn, groupID, channelID)
		}
		h.SubscribeGroup(ctx, conn, groupID)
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

func TestRealtimeFanout_MessageCreated_DeliversChannelAndGroupActivity(t *testing.T) {
	const (
		groupID      = "aaaaaaaaaaaaaaaaaaaaaaaa"
		targetChanID = "bbbbbbbbbbbbbbbbbbbbbbbb"
		otherChanID  = "cccccccccccccccccccccccc"
		senderID     = "dddddddddddddddddddddddd"
		messageID    = "eeeeeeeeeeeeeeeeeeeeeeee"
	)

	h := hub.New()

	// Client A is viewing targetChanID and subscribed to groupID.
	clientA, closeA := dialHubClient(t, h, groupID, targetChanID)
	defer closeA()

	// Client B is viewing otherChanID in the same groupID (should still get channel.activity).
	clientB, closeB := dialHubClient(t, h, groupID, otherChanID)
	defer closeB()

	time.Sleep(30 * time.Millisecond)

	ev := chatEvents.MessageCreated{
		Type:      chatEvents.TypeMessageCreated,
		GroupID:   groupID,
		ChannelID: targetChanID,
		Message: chatEvents.Message{
			ID:                messageID,
			AuthorID:          senderID,
			AuthorDisplayName: "Alice",
			Body:              "hello world",
			CreatedAt:         "2026-12-02T11:00:00Z",
		},
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	sc := &stubConsumer{msgs: make(chan wikafka.Incoming, 1)}
	sc.msgs <- wikafka.Incoming{Topic: "chat-events", Value: payload}
	close(sc.msgs)

	fanout := consumers.NewRealtimeFanout(sc, h, logger.New(logger.Options{Level: "error"}))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := fanout.Run(ctx); err != nil {
		t.Fatalf("fanout run: %v", err)
	}

	readCtx, readCancel := context.WithTimeout(context.Background(), time.Second)
	defer readCancel()

	// Client A should receive both message.created and channel.activity.
	var gotTypesA []string
	for i := 0; i < 2; i++ {
		_, msg, err := clientA.Read(readCtx)
		if err != nil {
			t.Fatalf("clientA read %d: %v", i, err)
		}
		var env struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(msg, &env); err != nil {
			t.Fatalf("unmarshal clientA msg: %v", err)
		}
		gotTypesA = append(gotTypesA, env.Type)
	}
	hasMsgCreated := false
	hasActivityA := false
	for _, tp := range gotTypesA {
		if tp == "message.created" {
			hasMsgCreated = true
		}
		if tp == realtime.TypeChannelActivity {
			hasActivityA = true
		}
	}
	if !hasMsgCreated || !hasActivityA {
		t.Fatalf("clientA expected message.created and channel.activity, got %v", gotTypesA)
	}

	// Client B (on otherChanID) should receive channel.activity with last_message preview.
	_, msgB, err := clientB.Read(readCtx)
	if err != nil {
		t.Fatalf("clientB read: %v", err)
	}
	var act realtime.ChannelActivityEvent
	if err := json.Unmarshal(msgB, &act); err != nil {
		t.Fatalf("unmarshal clientB activity: %v", err)
	}
	if act.Type != realtime.TypeChannelActivity {
		t.Fatalf("expected type %q, got %q", realtime.TypeChannelActivity, act.Type)
	}
	if act.GroupID != groupID || act.ChannelID != targetChanID {
		t.Fatalf("unexpected activity ids: group=%q channel=%q", act.GroupID, act.ChannelID)
	}
	if act.LastMessage.ID != messageID || act.LastMessage.BodyPreview != "hello world" {
		t.Fatalf("unexpected last_message: %+v", act.LastMessage)
	}
}

func TestRealtimeFanout_PrivateChannelDoesNotLeakGroupActivity(t *testing.T) {
	const (
		groupID     = "aaaaaaaaaaaaaaaaaaaaaaaa"
		privateChan = "bbbbbbbbbbbbbbbbbbbbbbbb"
		otherChanID = "cccccccccccccccccccccccc"
		senderID    = "dddddddddddddddddddddddd"
		messageID   = "eeeeeeeeeeeeeeeeeeeeeeee"
	)
	h := hub.New()

	clientA, closeA := dialHubClient(t, h, groupID, privateChan)
	defer closeA()
	clientB, closeB := dialHubClient(t, h, groupID, otherChanID)
	defer closeB()

	time.Sleep(30 * time.Millisecond)

	ev := chatEvents.MessageCreated{
		Type:        chatEvents.TypeMessageCreated,
		GroupID:     groupID,
		ChannelID:   privateChan,
		ChannelType: "text_only",
		IsPrivate:   true,
		Message: chatEvents.Message{
			ID:         messageID,
			ChannelSeq: 1,
			AuthorID:   senderID,
			Body:       "top secret",
			CreatedAt:  "2026-12-03T12:00:00Z",
		},
	}
	payload, err := chatEvents.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}

	consumer := &stubConsumer{msgs: make(chan wikafka.Incoming, 1)}
	consumer.msgs <- wikafka.Incoming{Value: payload}
	close(consumer.msgs)

	fanout := consumers.NewRealtimeFanout(consumer, h, logger.New(logger.Options{Service: "test", Env: "test", Level: "error"}))
	if err := fanout.Run(context.Background()); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("fanout run: %v", err)
	}

	readCtx, readCancel := context.WithTimeout(context.Background(), time.Second)
	defer readCancel()

	// Client A (subscribed to privateChan) receives message.created + redacted channel.activity.
	for i := 0; i < 2; i++ {
		_, msg, err := clientA.Read(readCtx)
		if err != nil {
			t.Fatalf("clientA read %d: %v", i, err)
		}
		var act realtime.ChannelActivityEvent
		if err := json.Unmarshal(msg, &act); err == nil && act.Type == realtime.TypeChannelActivity {
			if act.LastMessage.BodyPreview != "" {
				t.Fatalf("expected empty preview on private channel activity, got %q", act.LastMessage.BodyPreview)
			}
		}
	}

	// Client B (not subscribed to privateChan) must NOT receive channel.activity.
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer shortCancel()
	if _, msgB, err := clientB.Read(shortCtx); err == nil {
		t.Fatalf("expected clientB not to receive private channel activity, got %s", string(msgB))
	}
}

func TestRealtimeFanout_GatewayBroadcastGroupAndFiltered(t *testing.T) {
	const (
		groupID   = "aaaaaaaaaaaaaaaaaaaaaaaa"
		channelID = "bbbbbbbbbbbbbbbbbbbbbbbb"
	)
	h := hub.New()
	clientAllowed, closeAllowed := dialHubClient(t, h, groupID, channelID)
	defer closeAllowed()
	time.Sleep(30 * time.Millisecond)

	// Unfiltered group broadcast reaches group subscribers.
	rawGroup, _ := json.Marshal(consumers.GatewayBroadcastEvent{
		Type:    consumers.TypeGatewayBroadcast,
		GroupID: groupID,
		Payload: json.RawMessage(`{"type":"presence.updated","user_id":"u1"}`),
	})
	// Filtered broadcast for a different user is dropped for un-bound conns.
	rawFiltered, _ := json.Marshal(consumers.GatewayBroadcastEvent{
		Type:           consumers.TypeGatewayBroadcast,
		GroupID:        groupID,
		AllowedUserIDs: []string{"other-user"},
		Payload:        json.RawMessage(`{"type":"channels.updated","group_id":"` + groupID + `"}`),
	})

	msgCh := make(chan wikafka.Incoming, 2)
	msgCh <- wikafka.Incoming{Value: rawGroup}
	msgCh <- wikafka.Incoming{Value: rawFiltered}
	close(msgCh)
	consumer := &stubConsumer{msgs: msgCh}
	fanout := consumers.NewRealtimeFanout(consumer, h, logger.New(logger.Options{Service: "test", Env: "test", Level: "error"}))

	runCtx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_ = fanout.Run(runCtx)

	readCtx, readCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer readCancel()
	_, msg, err := clientAllowed.Read(readCtx)
	if err != nil {
		t.Fatalf("read group broadcast: %v", err)
	}
	if !strings.Contains(string(msg), `"presence.updated"`) {
		t.Fatalf("unexpected payload: %s", string(msg))
	}

	shortCtx, shortCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer shortCancel()
	if _, extra, err := clientAllowed.Read(shortCtx); err == nil {
		t.Fatalf("expected filtered broadcast not to reach unbound client, got %s", string(extra))
	}
}
