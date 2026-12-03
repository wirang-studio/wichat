package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	searchindexservice "github.com/wichat/wichat/backend/ms-chat/internal/search-index/service"
	searchrepo "github.com/wichat/wichat/backend/ms-chat/internal/search/repository"
	searchmock "github.com/wichat/wichat/backend/ms-chat/internal/search/repository/mock"
	"github.com/wichat/wichat/backend/ms-chat/internal/models"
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

type stubBackfillSource struct {
	rows []searchrepo.BackfillMessage
}

func (s stubBackfillSource) SearchMessagesFTS(_ context.Context, _, _ string, _ []string, _ int) ([]models.MessageSearchHit, error) {
	return nil, nil
}

func (s stubBackfillSource) ListMessagesForBackfill(_ context.Context, afterRowID string, limit int) ([]searchrepo.BackfillMessage, error) {
	var out []searchrepo.BackfillMessage
	for _, r := range s.rows {
		if afterRowID != "" && r.RowID <= afterRowID {
			continue
		}
		out = append(out, r)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func TestBackfillMessages(t *testing.T) {
	st := searchmock.NewState()
	svc := searchindexservice.NewService(searchmock.NewEsRepositoryMock(st), nil)
	now := time.Now().UTC()
	src := stubBackfillSource{
		rows: []searchrepo.BackfillMessage{
			{RowID: "1", MessagePublicID: "m1", GroupPublicID: "g1", ChannelPublicID: "c1", Body: "first", CreatedAt: now},
			{RowID: "2", MessagePublicID: "m2", GroupPublicID: "g1", ChannelPublicID: "c1", Body: "second", CreatedAt: now},
			{RowID: "3", MessagePublicID: "m3", GroupPublicID: "g1", ChannelPublicID: "c1", Body: "third", CreatedAt: now},
		},
	}

	total, err := svc.BackfillMessages(context.Background(), src, 2)
	if err != nil {
		t.Fatalf("BackfillMessages: %v", err)
	}
	if total != 3 {
		t.Fatalf("expected 3 backfilled, got %d", total)
	}
	if st.BulkCalls != 2 {
		t.Fatalf("expected 2 bulk batches, got %d", st.BulkCalls)
	}
	if len(st.Docs) != 3 || st.Docs[2].MessageID != "m3" {
		t.Fatalf("unexpected backfilled docs: %+v", st.Docs)
	}
}
