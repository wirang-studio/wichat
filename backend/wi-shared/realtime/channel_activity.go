package realtime

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
)

const TypeChannelActivity = "channel.activity"

const channelActivityPreviewMaxRunes = 160

// ChannelActivityLastMessage is the compact last-message summary pushed to group subscribers.
type ChannelActivityLastMessage struct {
	ID          string `json:"id"`
	SenderID    string `json:"sender_id"`
	BodyPreview string `json:"body_preview"`
	CreatedAt   string `json:"created_at"`
}

// ChannelActivityEvent notifies group subscribers of the latest message in a channel for sidebar previews.
type ChannelActivityEvent struct {
	Type        string                     `json:"type"`
	GroupID     string                     `json:"group_id"`
	ChannelID   string                     `json:"channel_id"`
	LastMessage ChannelActivityLastMessage `json:"last_message"`
}

func truncateActivityPreview(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) <= channelActivityPreviewMaxRunes {
		return trimmed
	}
	runes := []rune(trimmed)

	return string(runes[:channelActivityPreviewMaxRunes]) + "…"
}

// ChannelActivityFromMessageCreated builds a lightweight channel.activity frame from a Kafka message.created event.
func ChannelActivityFromMessageCreated(ev chatEvents.MessageCreated) ChannelActivityEvent {
	preview := truncateActivityPreview(ev.Message.Body)
	if ev.IsPrivate || ev.ChannelType == "dm" {
		preview = ""
	}

	return ChannelActivityEvent{
		Type:      TypeChannelActivity,
		GroupID:   ev.GroupID,
		ChannelID: ev.ChannelID,
		LastMessage: ChannelActivityLastMessage{
			ID:          ev.Message.ID,
			SenderID:    ev.Message.AuthorID,
			BodyPreview: preview,
			CreatedAt:   ev.Message.CreatedAt,
		},
	}
}

// MarshalChannelActivityEvent JSON-encodes a channel.activity frame from a message.created event.
func MarshalChannelActivityEvent(ev chatEvents.MessageCreated) ([]byte, error) {
	return json.Marshal(ChannelActivityFromMessageCreated(ev))
}
