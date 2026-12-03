package mock

import (
	"context"
	"sync"
	"time"

	"github.com/uptrace/bun"
	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	"github.com/wichat/wichat/backend/ms-chat/internal/outbox/repository"
	"github.com/wichat/wichat/backend/ms-chat/pkg/constants"
)

type record struct {
	models.EventOutboxRow
	PublishedAt    *time.Time
	NextAttemptAt  time.Time
	LockedUntil    *time.Time
	DeadLetteredAt *time.Time
}

// State is in-memory outbox storage for tests.
type State struct {
	mu      sync.Mutex
	seq     int
	Records []record
}

// NewState returns empty outbox mock storage.
func NewState() *State {
	return &State{}
}

type pgRepositoryMock struct {
	st *State
}

// NewPgRepositoryMock constructs an in-memory outbox store.
func NewPgRepositoryMock(st *State) repository.PgRepository {
	return pgRepositoryMock{st: st}
}

func (m pgRepositoryMock) Insert(_ context.Context, in models.EventOutboxInsert) error {
	return m.insertLocked(in)
}

func (m pgRepositoryMock) InsertInTx(_ context.Context, _ bun.Tx, in models.EventOutboxInsert) error {
	return m.insertLocked(in)
}

func (m pgRepositoryMock) insertLocked(in models.EventOutboxInsert) error {
	m.st.mu.Lock()
	defer m.st.mu.Unlock()

	m.st.seq++
	m.st.Records = append(m.st.Records, record{
		EventOutboxRow: models.EventOutboxRow{
			ID:              "outbox-" + in.EventID,
			EventID:         in.EventID,
			EventType:       in.EventType,
			PartitionKey:    in.PartitionKey,
			Payload:         in.Payload,
			CreatedAt:       in.CreatedAt,
			PublishAttempts: 0,
		},
	})

	return nil
}

func (m pgRepositoryMock) ClaimPending(_ context.Context, limit int) ([]models.EventOutboxRow, error) {
	m.st.mu.Lock()
	defer m.st.mu.Unlock()

	if limit <= 0 {
		limit = constants.OutboxPublishBatchSize
	}

	var out []models.EventOutboxRow
	now := time.Now().UTC()
	leaseUntil := now.Add(constants.OutboxClaimLease)
	for i, rec := range m.st.Records {
		if rec.PublishedAt != nil || rec.DeadLetteredAt != nil {
			continue
		}
		if !rec.NextAttemptAt.IsZero() && rec.NextAttemptAt.After(now) {
			continue
		}
		if rec.LockedUntil != nil && rec.LockedUntil.After(now) {
			continue
		}
		rec.LockedUntil = &leaseUntil
		m.st.Records[i] = rec
		out = append(out, rec.EventOutboxRow)
		if len(out) >= limit {
			break
		}
	}

	return out, nil
}

func (m pgRepositoryMock) MarkPublished(_ context.Context, id string, publishedAt time.Time) error {
	m.st.mu.Lock()
	defer m.st.mu.Unlock()

	for i, rec := range m.st.Records {
		if rec.ID == id {
			if rec.PublishedAt != nil {
				return constants.ErrNotFound
			}
			t := publishedAt
			rec.PublishedAt = &t
			m.st.Records[i] = rec

			return nil
		}
	}

	return constants.ErrNotFound
}

func (m pgRepositoryMock) RecordPublishFailure(_ context.Context, id, errMsg string) error {
	m.st.mu.Lock()
	defer m.st.mu.Unlock()

	for i, rec := range m.st.Records {
		if rec.ID == id {
			rec.PublishAttempts++
			rec.LockedUntil = nil
			backoff := time.Second << min(rec.PublishAttempts-1, 10)
			if backoff > constants.OutboxMaxBackoff {
				backoff = constants.OutboxMaxBackoff
			}
			rec.NextAttemptAt = time.Now().UTC().Add(backoff)
			if rec.PublishAttempts >= constants.OutboxMaxPublishAttempts {
				dl := time.Now().UTC()
				rec.DeadLetteredAt = &dl
			}
			m.st.Records[i] = rec

			return nil
		}
	}

	return constants.ErrNotFound
}

func (m pgRepositoryMock) PrunePublished(_ context.Context, olderThan time.Time) (int64, error) {
	m.st.mu.Lock()
	defer m.st.mu.Unlock()

	kept := m.st.Records[:0]
	var removed int64
	for _, rec := range m.st.Records {
		if rec.PublishedAt != nil && rec.PublishedAt.Before(olderThan) {
			removed++
			continue
		}
		kept = append(kept, rec)
	}
	m.st.Records = kept

	return removed, nil
}
