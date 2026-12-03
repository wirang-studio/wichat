package test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/delivery/ws"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	"github.com/wichat/wichat/backend/wi-shared/microservices"
	msuserchannel "github.com/wichat/wichat/backend/wi-shared/microservices/services/ms-user/grpc/channel"
	userv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/user/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubPresenceClient struct {
	mu           sync.Mutex
	tokens       []string
	heartbeatFn  func(in *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error)
	disconnectFn func(in *userv1.DisconnectPresenceRequest) (*userv1.DisconnectPresenceResponse, error)
}

func (s *stubPresenceClient) HeartbeatPresence(_ context.Context, in *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
	s.mu.Lock()
	s.tokens = append(s.tokens, in.GetAccessToken())
	fn := s.heartbeatFn
	s.mu.Unlock()
	if fn != nil {
		return fn(in)
	}
	return &userv1.HeartbeatPresenceResponse{
		UserId:          "user-1",
		PreviousStatus:  "online",
		EffectiveStatus: "online",
		IsOnline:        true,
	}, nil
}

func dialRealtimeWS(ctx context.Context, httpURL, token string) (*websocket.Conn, *http.Response, error) {
	wsURL := strings.Replace(httpURL, "http://", "ws://", 1)
	return websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		Subprotocols: []string{"bearer." + token},
	})
}

func (s *stubPresenceClient) DisconnectPresence(_ context.Context, in *userv1.DisconnectPresenceRequest) (*userv1.DisconnectPresenceResponse, error) {
	if s.disconnectFn != nil {
		return s.disconnectFn(in)
	}
	return &userv1.DisconnectPresenceResponse{}, nil
}

func (s *stubPresenceClient) SetManualPresence(context.Context, *userv1.SetManualPresenceRequest) (*userv1.SetManualPresenceResponse, error) {
	return &userv1.SetManualPresenceResponse{}, nil
}

func (s *stubPresenceClient) GetMyPresence(context.Context, *userv1.GetMyPresenceRequest) (*userv1.GetMyPresenceResponse, error) {
	return &userv1.GetMyPresenceResponse{}, nil
}

type stubGroupClient struct {
	groups []*userv1.GroupSummary
}

func (s stubGroupClient) ListMyGroups(context.Context, *userv1.ListMyGroupsRequest) (*userv1.ListMyGroupsResponse, error) {
	return &userv1.ListMyGroupsResponse{Groups: s.groups}, nil
}

func (stubGroupClient) CreateGroup(context.Context, *userv1.CreateGroupRequest) (*userv1.CreateGroupResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) DeleteGroup(context.Context, *userv1.DeleteGroupRequest) (*userv1.DeleteGroupResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) UploadGroupIcon(context.Context, *userv1.UploadGroupIconRequest) (*userv1.UploadGroupIconResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) UpdateGroupProfile(context.Context, *userv1.UpdateGroupProfileRequest) (*userv1.UpdateGroupProfileResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) UploadGroupBanner(context.Context, *userv1.UploadGroupBannerRequest) (*userv1.UploadGroupBannerResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) ReorderMyGroups(context.Context, *userv1.ReorderMyGroupsRequest) (*userv1.ReorderMyGroupsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func (stubGroupClient) ListGroupActivityLogs(context.Context, *userv1.ListGroupActivityLogsRequest) (*userv1.ListGroupActivityLogsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "unimplemented")
}

func TestRealtimeHeartbeatAuthRefreshAndInitialSync(t *testing.T) {
	t.Parallel()

	stub := &stubPresenceClient{}
	stub.heartbeatFn = func(in *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
		if in.GetAccessToken() == "expired-token" {
			return nil, status.Error(codes.Unauthenticated, "expired")
		}
		return &userv1.HeartbeatPresenceResponse{
			UserId:          "user-1",
			PreviousStatus:  "online",
			EffectiveStatus: "online",
			IsOnline:        true,
		}, nil
	}

	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = stub

	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, resp, err := dialRealtimeWS(ctx, srv.URL, "expired-token")
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

	// 1. Heartbeat with expired initial token triggers presence.auth_required.
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("write expired heartbeat: %v", err)
	}
	_, msg1, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read auth_required: %v", err)
	}
	var authFrame struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(msg1, &authFrame); err != nil {
		t.Fatalf("unmarshal auth_required: %v", err)
	}
	if authFrame.Type != "presence.auth_required" {
		t.Fatalf("expected presence.auth_required, got %q", authFrame.Type)
	}

	// 2. Heartbeat with refreshed access_token succeeds and emits initial presence.updated even when prev == effective.
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active","access_token":"fresh-token"}`)); err != nil {
		t.Fatalf("write fresh heartbeat: %v", err)
	}
	_, msg2, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read presence.updated: %v", err)
	}
	var updatedFrame struct {
		Type           string `json:"type"`
		UserID         string `json:"user_id"`
		PresenceStatus string `json:"presence_status"`
		IsOnline       bool   `json:"is_online"`
	}
	if err := json.Unmarshal(msg2, &updatedFrame); err != nil {
		t.Fatalf("unmarshal presence.updated: %v", err)
	}
	if updatedFrame.Type != "presence.updated" || updatedFrame.UserID != "user-1" || !updatedFrame.IsOnline || updatedFrame.PresenceStatus != "online" {
		t.Fatalf("unexpected presence.updated frame: %+v", updatedFrame)
	}

	// 3. Subsequent heartbeat without access_token reuses updated token ("fresh-token").
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("write third heartbeat: %v", err)
	}

	// Wait briefly for server to process third heartbeat before checking recorded tokens.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		n := len(stub.tokens)
		stub.mu.Unlock()
		if n >= 3 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.tokens) < 3 || stub.tokens[2] != "fresh-token" {
		t.Fatalf("expected 3rd heartbeat to use fresh-token, got %v", stub.tokens)
	}
}

func TestSubscribeGroupForbiddenKeepsConnectionAlive(t *testing.T) {
	t.Parallel()

	stub := &stubPresenceClient{}
	stub.heartbeatFn = func(in *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
		return &userv1.HeartbeatPresenceResponse{
			UserId:          "user-1",
			PreviousStatus:  "offline",
			EffectiveStatus: "online",
			IsOnline:        true,
		}, nil
	}

	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = stub
	ms.User.GRPC.Group = stubGroupClient{}

	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, resp, err := dialRealtimeWS(ctx, srv.URL, "test-token")
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

	deniedGroup := "aaaaaaaaaaaaaaaaaaaaaaaa"
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"subscribe_group","group_id":"`+deniedGroup+`"}`)); err != nil {
		t.Fatalf("write subscribe_group: %v", err)
	}
	_, msg, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read subscribe.denied: %v", err)
	}
	var denied struct {
		Type    string `json:"type"`
		Scope   string `json:"scope"`
		GroupID string `json:"group_id"`
		Code    string `json:"code"`
	}
	if err := json.Unmarshal(msg, &denied); err != nil {
		t.Fatalf("unmarshal subscribe.denied: %v", err)
	}
	if denied.Type != "subscribe.denied" || denied.Code != "forbidden" || denied.GroupID != deniedGroup {
		t.Fatalf("unexpected subscribe.denied: %+v", denied)
	}

	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("write heartbeat after denied subscribe: %v", err)
	}
	_, msg2, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read presence.updated after denied subscribe: %v", err)
	}
	var updated struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(msg2, &updated); err != nil {
		t.Fatalf("unmarshal presence.updated: %v", err)
	}
	if updated.Type != "presence.updated" {
		t.Fatalf("expected presence.updated after denied subscribe, got %q", updated.Type)
	}
}

func TestHeartbeatDegradesWhenPresenceUnavailable(t *testing.T) {
	t.Parallel()

	stub := &stubPresenceClient{}
	stub.heartbeatFn = func(_ *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
		return nil, status.Error(codes.Unavailable, "ms-user down")
	}
	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = stub

	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	conn, resp, err := dialRealtimeWS(ctx, srv.URL, "test-token")
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("write heartbeat: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("second heartbeat after downstream failure: %v", err)
	}
}

func TestRealtimeHeartbeatLoadSample(t *testing.T) {
	if testing.Short() {
		t.Skip("load sample")
	}
	stub := &stubPresenceClient{}
	var calls atomic.Int32
	stub.heartbeatFn = func(_ *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
		calls.Add(1)
		return &userv1.HeartbeatPresenceResponse{
			UserId:          "user-1",
			PreviousStatus:  "online",
			EffectiveStatus: "online",
			IsOnline:        true,
		}, nil
	}
	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = stub
	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	ctx := context.Background()
	conn, resp, err := dialRealtimeWS(ctx, srv.URL, "bench-token")
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

	frame := []byte(`{"type":"presence.heartbeat","activity":"active"}`)
	const heartbeats = 2_000
	start := time.Now()
	for i := 0; i < heartbeats; i++ {
		if err := conn.Write(ctx, websocket.MessageText, frame); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
	}
	elapsed := time.Since(start)
	t.Logf("api-gateway WS heartbeat sends: %d writes in %v (%.0f writes/s); downstream HeartbeatPresence calls=%d",
		heartbeats, elapsed, float64(heartbeats)/elapsed.Seconds(), calls.Load())
}

func wsWritePercentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func TestRealtimeMultiConnRealisticLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("load sample")
	}
	stub := &stubPresenceClient{}
	var calls atomic.Int32
	stub.heartbeatFn = func(_ *userv1.HeartbeatPresenceRequest) (*userv1.HeartbeatPresenceResponse, error) {
		calls.Add(1)
		time.Sleep(time.Duration(1+time.Now().UnixNano()%2) * time.Millisecond)
		return &userv1.HeartbeatPresenceResponse{
			UserId:          "user-1",
			PreviousStatus:  "online",
			EffectiveStatus: "online",
			IsOnline:        true,
		}, nil
	}
	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = stub
	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	const (
		conns          = 24
		heartbeatsEach = 50
	)
	frame := []byte(`{"type":"presence.heartbeat","activity":"active"}`)
	var (
		latMu sync.Mutex
		lats  []time.Duration
		errs  atomic.Int32
	)
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < conns; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx := context.Background()
			conn, resp, err := dialRealtimeWS(ctx, srv.URL, fmt.Sprintf("bench-%d", id))
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			if err != nil {
				errs.Add(int32(heartbeatsEach))
				return
			}
			activeConn := conn
			defer func() { _ = activeConn.Close(websocket.StatusNormalClosure, "") }()
			for beat := 0; beat < heartbeatsEach; beat++ {
				t0 := time.Now()
				if err := activeConn.Write(ctx, websocket.MessageText, frame); err != nil {
					errs.Add(1)
					continue
				}
				latMu.Lock()
				lats = append(lats, time.Since(t0))
				latMu.Unlock()
				if beat == heartbeatsEach/2 {
					_ = activeConn.Close(websocket.StatusNormalClosure, "")
					var redialResp *http.Response
					activeConn, redialResp, err = dialRealtimeWS(ctx, srv.URL, fmt.Sprintf("bench-%d", id))
					if redialResp != nil && redialResp.Body != nil {
						_ = redialResp.Body.Close()
					}
					if err != nil {
						errs.Add(int32(heartbeatsEach - beat - 1)) //nolint:gosec // G115 test counter
						return
					}
				}
			}
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	latMu.Lock()
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	sorted := append([]time.Duration(nil), lats...)
	latMu.Unlock()

	t.Logf("api-gateway realistic WS: conns=%d heartbeats/conn=%d client_writes=%d duration=%v throughput=%.0f/s downstream_calls=%d errors=%d",
		conns, heartbeatsEach, len(sorted), elapsed, float64(len(sorted))/elapsed.Seconds(), calls.Load(), errs.Load())
	maxLat := time.Duration(0)
	if len(sorted) > 0 {
		maxLat = sorted[len(sorted)-1]
	}
	t.Logf("gateway client write latency: p50=%v p95=%v p99=%v max=%v",
		wsWritePercentile(sorted, 0.50),
		wsWritePercentile(sorted, 0.95),
		wsWritePercentile(sorted, 0.99),
		maxLat,
	)
}

type stubTypingChannelClient struct {
	msuserchannel.Client
}

func (s *stubTypingChannelClient) AssertGroupChannelAccess(_ context.Context, _ *userv1.AssertGroupChannelAccessRequest) (*userv1.AssertGroupChannelAccessResponse, error) {
	return &userv1.AssertGroupChannelAccessResponse{}, nil
}

func TestRealtimeTypingStartRelayAndThrottle(t *testing.T) {
	t.Parallel()

	groupID := "0123456789abcdef01234567"
	channelID := "fedcba9876543210fedcba98"

	ms := &microservices.Clients{}
	ms.User.GRPC.Presence = &stubPresenceClient{}
	ms.User.GRPC.Channel = &stubTypingChannelClient{}

	h := ws.NewHandler(ms, hub.New(), logger.New(logger.Options{Service: "gateway-test", Env: "test", Level: "error"}), "")
	srv := httptest.NewServer(http.HandlerFunc(h.Realtime))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sender, resp1, err := dialRealtimeWS(ctx, srv.URL, "sender-tok")
	if resp1 != nil && resp1.Body != nil {
		_ = resp1.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial sender: %v", err)
	}
	defer func() { _ = sender.Close(websocket.StatusNormalClosure, "") }()

	viewer, resp2, err := dialRealtimeWS(ctx, srv.URL, "viewer-tok")
	if resp2 != nil && resp2.Body != nil {
		_ = resp2.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial viewer: %v", err)
	}
	defer func() { _ = viewer.Close(websocket.StatusNormalClosure, "") }()

	// Authenticate sender via presence.heartbeat (first frame).
	if err := sender.Write(ctx, websocket.MessageText, []byte(`{"type":"presence.heartbeat","activity":"active"}`)); err != nil {
		t.Fatalf("sender heartbeat: %v", err)
	}
	if _, _, err := sender.Read(ctx); err != nil {
		t.Fatalf("sender read heartbeat ack: %v", err)
	}

	subFrame, _ := json.Marshal(map[string]string{
		"type":       "subscribe",
		"group_id":   groupID,
		"channel_id": channelID,
	})
	if err := sender.Write(ctx, websocket.MessageText, subFrame); err != nil {
		t.Fatalf("sender subscribe: %v", err)
	}
	if err := viewer.Write(ctx, websocket.MessageText, subFrame); err != nil {
		t.Fatalf("viewer subscribe: %v", err)
	}
	time.Sleep(50 * time.Millisecond)

	typingFrame, _ := json.Marshal(map[string]string{
		"type":       "typing.start",
		"group_id":   groupID,
		"channel_id": channelID,
	})
	// Send two typing.start frames immediately; the second must be throttled.
	if err := sender.Write(ctx, websocket.MessageText, typingFrame); err != nil {
		t.Fatalf("sender typing 1: %v", err)
	}
	if err := sender.Write(ctx, websocket.MessageText, typingFrame); err != nil {
		t.Fatalf("sender typing 2: %v", err)
	}

	_, raw, err := viewer.Read(ctx)
	if err != nil {
		t.Fatalf("viewer read typing: %v", err)
	}
	var got struct {
		Type      string `json:"type"`
		GroupID   string `json:"group_id"`
		ChannelID string `json:"channel_id"`
		UserID    string `json:"user_id"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal typing: %v", err)
	}
	if got.Type != "typing.start" || got.GroupID != groupID || got.ChannelID != channelID || got.UserID != "user-1" {
		t.Fatalf("unexpected typing event: %+v", got)
	}

	shortCtx, shortCancel := context.WithTimeout(ctx, 120*time.Millisecond)
	defer shortCancel()
	if _, extra, err := viewer.Read(shortCtx); err == nil {
		t.Fatalf("expected second typing.start to be throttled, got %s", string(extra))
	}
}
