package realtime_test

import (
	"encoding/json"
	"strings"
	"testing"

	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
	"github.com/wichat/wichat/backend/wi-shared/realtime"
)

func TestMarshalChannelActivityEvent_TruncatesAndMapsFields(t *testing.T) {
	longBody := "  " + strings.Repeat("a", 180) + "  "
	ev := chatEvents.MessageCreated{
		Type:      chatEvents.TypeMessageCreated,
		GroupID:   "grp-1",
		ChannelID: "ch-1",
		Message: chatEvents.Message{
			ID:        "msg-1",
			AuthorID:  "usr-1",
			Body:      longBody,
			CreatedAt: "2026-12-02T10:00:00Z",
		},
	}

	raw, err := realtime.MarshalChannelActivityEvent(ev)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded realtime.ChannelActivityEvent
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Type != realtime.TypeChannelActivity || decoded.GroupID != "grp-1" || decoded.ChannelID != "ch-1" {
		t.Fatalf("unexpected header: %+v", decoded)
	}
	if decoded.LastMessage.ID != "msg-1" || decoded.LastMessage.SenderID != "usr-1" || decoded.LastMessage.CreatedAt != "2026-12-02T10:00:00Z" {
		t.Fatalf("unexpected last_message: %+v", decoded.LastMessage)
	}
	if !strings.HasSuffix(decoded.LastMessage.BodyPreview, "…") {
		t.Fatalf("expected truncated ellipsis, got %q", decoded.LastMessage.BodyPreview)
	}
}
