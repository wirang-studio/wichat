package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	outboxmock "github.com/wichat/wichat/backend/ms-chat/internal/outbox/repository/mock"
	outboxservice "github.com/wichat/wichat/backend/ms-chat/internal/outbox/service"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func TestRunRelay_noRows(t *testing.T) {
	st := outboxmock.NewState()
	appLog := logger.New(logger.Options{Level: "error", Service: "ms-chat-test"})
	svc := outboxservice.NewService(outboxmock.NewPgRepositoryMock(st), nil, "chat-events", appLog)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_ = svc.RunRelay(ctx)
}

func TestClaimPending_LeaseAndBackoff(t *testing.T) {
	st := outboxmock.NewState()
	repo := outboxmock.NewPgRepositoryMock(st)
	ctx := context.Background()

	now := time.Now().UTC()
	if err := repo.Insert(ctx, models.EventOutboxInsert{
		EventID:      "ev-1",
		EventType:    "message.created",
		PartitionKey: "c1",
		Payload:      []byte(`{"ok":true}`),
		CreatedAt:    now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, models.EventOutboxInsert{
		EventID:      "ev-2",
		EventType:    "message.created",
		PartitionKey: "c1",
		Payload:      []byte(`{"ok":true}`),
		CreatedAt:    now,
	}); err != nil {
		t.Fatal(err)
	}

	firstClaim, err := repo.ClaimPending(ctx, 1)
	if err != nil || len(firstClaim) != 1 || firstClaim[0].EventID != "ev-1" {
		t.Fatalf("firstClaim: %+v err=%v", firstClaim, err)
	}

	// Second concurrent worker must skip locked ev-1 and claim ev-2.
	secondClaim, err := repo.ClaimPending(ctx, 1)
	if err != nil || len(secondClaim) != 1 || secondClaim[0].EventID != "ev-2" {
		t.Fatalf("secondClaim: %+v err=%v", secondClaim, err)
	}

	// Recording failure on ev-1 schedules backoff so it won't block subsequent claims.
	if err := repo.RecordPublishFailure(ctx, firstClaim[0].ID, "broker down"); err != nil {
		t.Fatal(err)
	}
	thirdClaim, err := repo.ClaimPending(ctx, 10)
	if err != nil || len(thirdClaim) != 0 {
		t.Fatalf("expected ev-1 backed off and ev-2 still leased, got %+v err=%v", thirdClaim, err)
	}
}
