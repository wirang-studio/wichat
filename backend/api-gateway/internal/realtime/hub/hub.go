package hub

import (
	"context"
	"fmt"
	"sync"

	"github.com/coder/websocket"
	"github.com/wichat/wichat/backend/wi-shared/realtime"
)

// Hub tracks WebSocket subscribers per group channel and per group for realtime fanout.
type Hub struct {
	mu        sync.RWMutex
	nextSubID uint64
	subs      map[string]map[*websocket.Conn]uint64
	groupSubs map[string]map[*websocket.Conn]uint64
	writeMu   map[*websocket.Conn]*sync.Mutex
}

// New builds an in-memory subscription registry.
func New() *Hub {
	return &Hub{
		subs:      make(map[string]map[*websocket.Conn]uint64),
		groupSubs: make(map[string]map[*websocket.Conn]uint64),
		writeMu:   make(map[*websocket.Conn]*sync.Mutex),
	}
}

// BindConn registers per-connection write serialization (call once per accepted socket).
func (h *Hub) BindConn(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.writeMu[conn] == nil {
		h.writeMu[conn] = &sync.Mutex{}
	}
}

// UnbindConn drops the write lock entry when the socket closes.
func (h *Hub) UnbindConn(conn *websocket.Conn) {
	h.mu.Lock()
	delete(h.writeMu, conn)
	h.mu.Unlock()
}

// WriteText sends a text frame with the connection write lock held.
func (h *Hub) WriteText(ctx context.Context, conn *websocket.Conn, payload []byte) error {
	h.mu.RLock()
	mu := h.writeMu[conn]
	h.mu.RUnlock()
	if mu == nil {
		return fmt.Errorf("hub: connection not bound")
	}
	mu.Lock()
	defer mu.Unlock()

	return conn.Write(ctx, websocket.MessageText, payload)
}

func (h *Hub) subscribeBucket(
	ctx context.Context,
	bucketMap map[string]map[*websocket.Conn]uint64,
	key string,
	conn *websocket.Conn,
) {
	h.mu.Lock()
	if ctx.Err() != nil {
		h.mu.Unlock()
		return
	}
	h.nextSubID++
	subID := h.nextSubID
	if bucketMap[key] == nil {
		bucketMap[key] = make(map[*websocket.Conn]uint64)
	}
	bucketMap[key][conn] = subID
	h.mu.Unlock()

	<-ctx.Done()

	h.mu.Lock()
	// Only remove if this goroutine still owns the active subscription for conn.
	if bucket := bucketMap[key]; bucket != nil && bucket[conn] == subID {
		delete(bucket, conn)
		if len(bucket) == 0 {
			delete(bucketMap, key)
		}
	}
	h.mu.Unlock()
}

// Subscribe registers conn for groupID+channelID until ctx is canceled.
func (h *Hub) Subscribe(ctx context.Context, conn *websocket.Conn, groupID, channelID string) {
	h.subscribeBucket(ctx, h.subs, realtime.ChannelKey(groupID, channelID), conn)
}

// SubscribeGroup registers conn for group-level events (e.g. presence) until ctx is canceled.
func (h *Hub) SubscribeGroup(ctx context.Context, conn *websocket.Conn, groupID string) {
	h.subscribeBucket(ctx, h.groupSubs, groupID, conn)
}

func (h *Hub) deliverToBucket(bucketMap map[string]map[*websocket.Conn]uint64, key string, payload []byte) error {
	h.mu.RLock()
	bucket := bucketMap[key]
	targets := make([]*websocket.Conn, 0, len(bucket))
	for conn := range bucket {
		targets = append(targets, conn)
	}
	h.mu.RUnlock()

	if len(targets) == 0 {
		return nil
	}

	writeCtx := context.Background()
	for _, conn := range targets {
		_ = h.WriteText(writeCtx, conn, payload)
	}

	return nil
}

// Deliver writes payload to all subscribers on the channel (no-op when empty).
func (h *Hub) Deliver(groupID, channelID string, payload []byte) error {
	return h.deliverToBucket(h.subs, realtime.ChannelKey(groupID, channelID), payload)
}

// DeliverGroup writes payload to all subscribers on the group (no-op when empty).
func (h *Hub) DeliverGroup(groupID string, payload []byte) error {
	return h.deliverToBucket(h.groupSubs, groupID, payload)
}
