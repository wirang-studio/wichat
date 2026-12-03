package service_test

import (
	"context"
	"encoding/json"
	"testing"

	searchindexservice "github.com/wichat/wichat/backend/ms-chat/internal/search-index/service"
	searchmock "github.com/wichat/wichat/backend/ms-chat/internal/search/repository/mock"
	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
)

func TestIndexKafkaValue_deleted(t *testing.T) {
	st := searchmock.NewState()
	svc := searchindexservice.NewService(searchmock.NewEsRepositoryMock(st), nil)

	payload, err := json.Marshal(chatEvents.MessageDeleted{
		Type:      chatEvents.TypeMessageDeleted,
		GroupID:   "g1",
		ChannelID: "c1",
		MessageID: "m-public",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.IndexKafkaValue(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	if len(st.DeletedIDs) != 1 || st.DeletedIDs[0] != "m-public" {
		t.Fatalf("deleted ids: %v", st.DeletedIDs)
	}
}

func TestIndexKafkaValue_poisonPayload(t *testing.T) {
	svc := searchindexservice.NewService(searchmock.NewEsRepositoryMock(searchmock.NewState()), nil)
	err := svc.IndexKafkaValue(context.Background(), []byte(`{`))
	if err == nil || !searchindexservice.InvalidEventPayload(err) {
		t.Fatalf("expected invalid payload, got %v", err)
	}
}

func TestIndexKafkaBatch_MixedAndPoison(t *testing.T) {
	st := searchmock.NewState()
	svc := searchindexservice.NewService(searchmock.NewEsRepositoryMock(st), nil)

	createdPayload, err := json.Marshal(chatEvents.MessageCreated{
		Type:      chatEvents.TypeMessageCreated,
		GroupID:   "g1",
		ChannelID: "c1",
		Message: chatEvents.Message{
			ID:       "m1",
			AuthorID: "u1",
			Body:     "hello batch",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	deletedPayload, err := json.Marshal(chatEvents.MessageDeleted{
		Type:      chatEvents.TypeMessageDeleted,
		GroupID:   "g1",
		ChannelID: "c1",
		MessageID: "m2",
	})
	if err != nil {
		t.Fatal(err)
	}

	poison, err := svc.IndexKafkaBatch(context.Background(), [][]byte{
		createdPayload,
		[]byte(`{`),
		deletedPayload,
	})
	if err != nil {
		t.Fatalf("batch failed: %v", err)
	}
	if len(poison) != 1 || poison[0] != 1 {
		t.Fatalf("expected poison [1], got %v", poison)
	}
	if st.BulkCalls != 1 {
		t.Fatalf("expected 1 Bulk call, got %d", st.BulkCalls)
	}
	if len(st.Docs) != 1 || st.Docs[0].MessageID != "m1" {
		t.Fatalf("expected m1 indexed, got %+v", st.Docs)
	}
	if len(st.DeletedIDs) != 1 || st.DeletedIDs[0] != "m2" {
		t.Fatalf("expected m2 deleted, got %v", st.DeletedIDs)
	}
}
