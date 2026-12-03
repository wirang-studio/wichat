package hub

import (
	"context"
	"fmt"
	"strings"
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
	connUser  map[*websocket.Conn]string
}

// New builds an in-memory subscription registry.
func New() *Hub {
	return &Hub{
		subs:      make(map[string]map[*websocket.Conn]uint64),
		groupSubs: make(map[string]map[*websocket.Conn]uint64),
		writeMu:   make(map[*websocket.Conn]*sync.Mutex),
		connUser:  make(map[*websocket.Conn]string),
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

// SetConnUser associates an authenticated user ID with a bound WebSocket connection.
func (h *Hub) SetConnUser(conn *websocket.Conn, userID string) {
	if conn == nil || userID == "" {
		return
	}
	h.mu.Lock()
	h.connUser[conn] = userID
	h.mu.Unlock()
}

// UnbindConn drops the write lock entry and user association when the socket closes.
func (h *Hub) UnbindConn(conn *websocket.Conn) {
	h.mu.Lock()
	delete(h.writeMu, conn)
	delete(h.connUser, conn)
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

// DeliverGroupFiltered writes payload only to group subscribers whose userID is in allowedUserIDs.
func (h *Hub) DeliverGroupFiltered(groupID string, allowedUserIDs map[string]struct{}, payload []byte) error {
	if len(allowedUserIDs) == 0 {
		return nil
	}
	h.mu.RLock()
	bucket := h.groupSubs[groupID]
	targets := make([]*websocket.Conn, 0, len(bucket))
	for conn := range bucket {
		if uid := h.connUser[conn]; uid != "" {
			if _, ok := allowedUserIDs[uid]; ok {
				targets = append(targets, conn)
			}
		}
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

// DeliverGroupChannelSubscribers writes payload to group subscribers who are also subscribed to channelID.
func (h *Hub) DeliverGroupChannelSubscribers(groupID, channelID string, payload []byte) error {
	key := realtime.ChannelKey(groupID, channelID)
	h.mu.RLock()
	groupBucket := h.groupSubs[groupID]
	chanBucket := h.subs[key]
	targets := make([]*websocket.Conn, 0, len(chanBucket))
	for conn := range chanBucket {
		if _, ok := groupBucket[conn]; ok {
			targets = append(targets, conn)
		}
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

// RevokeUserGroup removes all group and channel subscriptions for userID within groupID.
func (h *Hub) RevokeUserGroup(groupID, userID string) {
	if groupID == "" || userID == "" {
		return
	}
	prefix := "chat:g:" + groupID + ":c:"
	h.mu.Lock()
	defer h.mu.Unlock()

	if bucket := h.groupSubs[groupID]; bucket != nil {
		for conn := range bucket {
			if h.connUser[conn] == userID {
				delete(bucket, conn)
			}
		}
		if len(bucket) == 0 {
			delete(h.groupSubs, groupID)
		}
	}

	for key, bucket := range h.subs {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		for conn := range bucket {
			if h.connUser[conn] == userID {
				delete(bucket, conn)
			}
		}
		if len(bucket) == 0 {
			delete(h.subs, key)
		}
	}
}

// RevokeUserChannel removes channel subscriptions for userID (or all subscribers when userID is empty).
func (h *Hub) RevokeUserChannel(groupID, channelID, userID string) {
	if groupID == "" || channelID == "" {
		return
	}
	key := realtime.ChannelKey(groupID, channelID)
	h.mu.Lock()
	defer h.mu.Unlock()

	bucket := h.subs[key]
	if bucket == nil {
		return
	}
	if userID == "" {
		delete(h.subs, key)
		return
	}
	for conn := range bucket {
		if h.connUser[conn] == userID {
			delete(bucket, conn)
		}
	}
	if len(bucket) == 0 {
		delete(h.subs, key)
	}
}
