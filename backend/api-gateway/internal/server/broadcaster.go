package server

import (
	"context"
	"encoding/json"
	"time"

	kafkaconsumers "github.com/wichat/wichat/backend/api-gateway/internal/kafka/consumers"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
)

type groupBroadcaster interface {
	DeliverGroup(groupID string, payload []byte) error
	DeliverGroupFiltered(groupID string, allowedUserIDs map[string]struct{}, payload []byte) error
	RevokeUserChannel(groupID, channelID, userID string)
}

type kafkaBroadcaster struct {
	producer wikafka.Producer
	topic    string
	local    *hub.Hub
}

func newKafkaBroadcaster(producer wikafka.Producer, topic string, local *hub.Hub) groupBroadcaster {
	return kafkaBroadcaster{producer: producer, topic: topic, local: local}
}

func (b kafkaBroadcaster) DeliverGroup(groupID string, payload []byte) error {
	return b.publishOrLocal(groupID, nil, payload)
}

func (b kafkaBroadcaster) RevokeUserChannel(groupID, channelID, userID string) {
	if b.local != nil {
		b.local.RevokeUserChannel(groupID, channelID, userID)
	}
}

func (b kafkaBroadcaster) DeliverGroupFiltered(groupID string, allowedUserIDs map[string]struct{}, payload []byte) error {
	if len(allowedUserIDs) == 0 {
		return nil
	}
	ids := make([]string, 0, len(allowedUserIDs))
	for uid := range allowedUserIDs {
		if uid != "" {
			ids = append(ids, uid)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return b.publishOrLocal(groupID, ids, payload)
}

func (b kafkaBroadcaster) publishOrLocal(groupID string, allowedIDs []string, payload []byte) error {
	if b.producer == nil || b.topic == "" {
		if len(allowedIDs) > 0 {
			allowed := make(map[string]struct{}, len(allowedIDs))
			for _, id := range allowedIDs {
				allowed[id] = struct{}{}
			}
			return b.local.DeliverGroupFiltered(groupID, allowed, payload)
		}
		return b.local.DeliverGroup(groupID, payload)
	}

	evBytes, err := json.Marshal(kafkaconsumers.GatewayBroadcastEvent{
		Type:           kafkaconsumers.TypeGatewayBroadcast,
		GroupID:        groupID,
		AllowedUserIDs: allowedIDs,
		Payload:        json.RawMessage(payload),
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return b.producer.Publish(ctx, b.topic, []byte(groupID), evBytes)
}
