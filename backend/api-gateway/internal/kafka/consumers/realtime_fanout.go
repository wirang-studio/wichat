package consumers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	"github.com/wichat/wichat/backend/wi-shared/realtime"
)

// RealtimeFanout consumes chat-events and pushes to local WebSocket subscribers.
type RealtimeFanout interface {
	Run(ctx context.Context) error
}

type realtimeFanout struct {
	consumer wikafka.Consumer
	hub      *hub.Hub
	log      logger.Logger
}

var errInvalidFanoutPayload = errors.New("invalid fanout payload")

// TypeGatewayBroadcast carries HTTP-triggered group/DM WS broadcasts across api-gateway replicas.
const TypeGatewayBroadcast = "gateway.broadcast"

// GatewayBroadcastEvent is a serialized group or filtered-group WS payload relayed via Kafka.
type GatewayBroadcastEvent struct {
	Type           string          `json:"type"`
	GroupID        string          `json:"group_id"`
	AllowedUserIDs []string        `json:"allowed_user_ids,omitempty"`
	Payload        json.RawMessage `json:"payload"`
}

// NewRealtimeFanout wires the gateway Kafka → WebSocket fanout.
func NewRealtimeFanout(consumer wikafka.Consumer, h *hub.Hub, log logger.Logger) RealtimeFanout {
	return realtimeFanout{consumer: consumer, hub: h, log: log}
}

func (r realtimeFanout) Run(ctx context.Context) error {
	r.log.Info("realtime fanout running")

	for {
		in, err := r.consumer.Read(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return nil
			}
			return err
		}

		if err := r.handleUntilCommitted(ctx, in); err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return nil
			}
			r.log.Error("realtime fanout poison payload", "err", err)
		}

		if err := r.consumer.Commit(ctx, in); err != nil {
			r.log.Error("realtime fanout commit", "err", err)
		}
	}
}

func fanoutRetryDelays() []time.Duration {
	return []time.Duration{50 * time.Millisecond, 200 * time.Millisecond, 500 * time.Millisecond}
}

func (r realtimeFanout) handleUntilCommitted(ctx context.Context, in wikafka.Incoming) error {
	backoffs := fanoutRetryDelays()
	const maxWait = 15 * time.Second
	for attempt := 0; ; attempt++ {
		err := r.handle(in)
		if err == nil || errors.Is(err, errInvalidFanoutPayload) {
			return err
		}
		wait := maxWait
		if attempt < len(backoffs) {
			wait = backoffs[attempt]
		} else if attempt < len(backoffs)+5 {
			wait = min(maxWait, time.Second<<uint(attempt-len(backoffs)))
		}
		r.log.Error("realtime fanout handle failed; retrying in place", "attempt", attempt+1, "wait", wait, "err", err)
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (r realtimeFanout) handle(in wikafka.Incoming) error {
	value, err := chatEvents.NormalizePayload(in.Value)
	if err != nil {
		return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
	}

	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(value, &head); err != nil {
		return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
	}

	switch strings.TrimSpace(head.Type) {
	case chatEvents.TypeMessageCreated:
		var ev chatEvents.MessageCreated
		if err := json.Unmarshal(value, &ev); err != nil {
			return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
		}
		if err := r.deliver(ev.GroupID, ev.ChannelID, func() ([]byte, error) {
			return realtime.MarshalMessageCreatedEvent(ev)
		}); err != nil {
			return err
		}
		if activityPayload, mErr := realtime.MarshalChannelActivityEvent(ev); mErr == nil {
			if ev.IsPrivate || ev.ChannelType == "dm" {
				_ = r.hub.DeliverGroupChannelSubscribers(ev.GroupID, ev.ChannelID, activityPayload)
			} else {
				_ = r.hub.DeliverGroup(ev.GroupID, activityPayload)
			}
		}
		return nil
	case chatEvents.TypeMessageUpdated:
		var ev chatEvents.MessageUpdated
		if err := json.Unmarshal(value, &ev); err != nil {
			return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
		}
		return r.deliver(ev.GroupID, ev.ChannelID, func() ([]byte, error) {
			return realtime.MarshalMessageUpdatedEvent(ev)
		})
	case chatEvents.TypeMessageDeleted:
		var ev chatEvents.MessageDeleted
		if err := json.Unmarshal(value, &ev); err != nil {
			return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
		}
		return r.deliver(ev.GroupID, ev.ChannelID, func() ([]byte, error) {
			return realtime.MarshalMessageDeletedEvent(ev)
		})
	case chatEvents.TypeMessageReactionsUpdated:
		var ev chatEvents.MessageReactionsUpdated
		if err := json.Unmarshal(value, &ev); err != nil {
			return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
		}
		return r.deliver(ev.GroupID, ev.ChannelID, func() ([]byte, error) {
			return realtime.MarshalMessageReactionsUpdatedEvent(ev)
		})
	case TypeGatewayBroadcast:
		var ev GatewayBroadcastEvent
		if err := json.Unmarshal(value, &ev); err != nil {
			return fmt.Errorf("%w: %w", errInvalidFanoutPayload, err)
		}
		if ev.GroupID == "" || len(ev.Payload) == 0 {
			return fmt.Errorf("%w: missing group or payload", errInvalidFanoutPayload)
		}
		if len(ev.AllowedUserIDs) > 0 {
			allowed := make(map[string]struct{}, len(ev.AllowedUserIDs))
			for _, uid := range ev.AllowedUserIDs {
				if uid != "" {
					allowed[uid] = struct{}{}
				}
			}
			return r.hub.DeliverGroupFiltered(ev.GroupID, allowed, ev.Payload)
		}
		return r.hub.DeliverGroup(ev.GroupID, ev.Payload)
	default:
		return nil
	}
}

func (r realtimeFanout) deliver(groupID, channelID string, marshalFn func() ([]byte, error)) error {
	if groupID == "" || channelID == "" {
		return fmt.Errorf("missing group or channel in event")
	}
	payload, err := marshalFn()
	if err != nil {
		return err
	}

	return r.hub.Deliver(groupID, channelID, payload)
}
