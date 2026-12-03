package hub

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/wichat/wichat/backend/wi-shared/realtime"
)

const (
	sendQueueSize = 256
	writeTimeout  = 15 * time.Second
)

type clientConn struct {
	conn      *websocket.Conn
	send      chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

func (c *clientConn) stop() {
	c.closeOnce.Do(func() {
		close(c.done)
	})
}

// Hub tracks WebSocket subscribers per group channel and per group for realtime fanout.
type Hub struct {
	mu        sync.RWMutex
	nextSubID uint64
	subs      map[string]map[*websocket.Conn]uint64
	groupSubs map[string]map[*websocket.Conn]uint64
	writeMu   map[*websocket.Conn]*sync.Mutex
	connUser  map[*websocket.Conn]string
	clients   map[*websocket.Conn]*clientConn
}

// New builds an in-memory subscription registry.
func New() *Hub {
	return &Hub{
		subs:      make(map[string]map[*websocket.Conn]uint64),
		groupSubs: make(map[string]map[*websocket.Conn]uint64),
		writeMu:   make(map[*websocket.Conn]*sync.Mutex),
		connUser:  make(map[*websocket.Conn]string),
		clients:   make(map[*websocket.Conn]*clientConn),
	}
}

// BindConn registers per-connection write serialization and async send queue (call once per accepted socket).
func (h *Hub) BindConn(conn *websocket.Conn) {
	h.mu.Lock()
	if h.writeMu[conn] == nil {
		h.writeMu[conn] = &sync.Mutex{}
	}
	var started *clientConn
	if h.clients[conn] == nil {
		started = &clientConn{
			conn: conn,
			send: make(chan []byte, sendQueueSize),
			done: make(chan struct{}),
		}
		h.clients[conn] = started
	}
	h.mu.Unlock()
	if started != nil {
		go h.writePump(started)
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

// UnbindConn drops the write lock entry, send queue, and user association when the socket closes.
func (h *Hub) UnbindConn(conn *websocket.Conn) {
	h.mu.Lock()
	c := h.clients[conn]
	delete(h.clients, conn)
	delete(h.writeMu, conn)
	delete(h.connUser, conn)
	h.mu.Unlock()
	if c != nil {
		c.stop()
	}
}

func (h *Hub) writePump(c *clientConn) {
	for {
		select {
		case <-c.done:
			return
		case payload := <-c.send:
			writeCtx, cancel := context.WithTimeout(context.Background(), writeTimeout)
			err := h.WriteText(writeCtx, c.conn, payload)
			cancel()
			if err != nil {
				_ = c.conn.Close(websocket.StatusGoingAway, "write failed")
				h.UnbindConn(c.conn)
				return
			}
		}
	}
}

func (h *Hub) enqueueTargets(targets []*websocket.Conn, payload []byte) {
	if len(targets) == 0 {
		return
	}
	h.mu.RLock()
	conns := make([]*clientConn, 0, len(targets))
	for _, conn := range targets {
		if c := h.clients[conn]; c != nil {
			conns = append(conns, c)
		}
	}
	h.mu.RUnlock()

	var evict []*clientConn
	for _, c := range conns {
		select {
		case <-c.done:
		case c.send <- payload:
		default:
			evict = append(evict, c)
		}
	}
	for _, c := range evict {
		h.UnbindConn(c.conn)
		go func(slow *clientConn) {
			_ = slow.conn.Close(websocket.StatusPolicyViolation, "slow consumer")
		}(c)
	}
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

	h.enqueueTargets(targets, payload)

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

	h.enqueueTargets(targets, payload)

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

	h.enqueueTargets(targets, payload)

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
