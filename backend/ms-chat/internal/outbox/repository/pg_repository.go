package repository

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	"github.com/wichat/wichat/backend/ms-chat/pkg/constants"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// PgRepository persists event_outbox rows.
type PgRepository interface {
	Insert(ctx context.Context, in models.EventOutboxInsert) error
	InsertInTx(ctx context.Context, tx bun.Tx, in models.EventOutboxInsert) error
	ClaimPending(ctx context.Context, limit int) ([]models.EventOutboxRow, error)
	MarkPublished(ctx context.Context, id string, publishedAt time.Time) error
	RecordPublishFailure(ctx context.Context, id, errMsg string) error
	PrunePublished(ctx context.Context, olderThan time.Time) (int64, error)
}

type pgRepository struct {
	db  *bun.DB
	log logger.Logger
}

// NewPgRepository constructs an outbox Postgres store.
func NewPgRepository(db *bun.DB, log logger.Logger) PgRepository {
	return pgRepository{db: db, log: log}
}

func (r pgRepository) Insert(ctx context.Context, in models.EventOutboxInsert) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		return r.InsertInTx(ctx, tx, in)
	})
}

func (r pgRepository) InsertInTx(ctx context.Context, tx bun.Tx, in models.EventOutboxInsert) error {
	row, err := models.EventOutboxRowFromInsert(uuid.NewString(), in)
	if err != nil {
		return err
	}
	_, err = tx.NewInsert().Model(&row).Exec(ctx)
	if err != nil {
		r.logIfInfraErr("InsertInTx", err)
	}

	return err
}

func (r pgRepository) ClaimPending(ctx context.Context, limit int) ([]models.EventOutboxRow, error) {
	if limit <= 0 {
		limit = constants.OutboxPublishBatchSize
	}

	leaseMS := constants.OutboxClaimLease.Milliseconds()
	var tableRows []models.EventOutboxTable
	err := r.db.NewRaw(`
		WITH picked AS (
			SELECT id
			FROM event_outbox
			WHERE published_at IS NULL
			  AND dead_lettered_at IS NULL
			  AND next_attempt_at <= now()
			  AND (locked_until IS NULL OR locked_until < now())
			ORDER BY created_at ASC
			LIMIT ?
			FOR UPDATE SKIP LOCKED
		)
		UPDATE event_outbox AS ob
		SET locked_until = now() + (? * interval '1 millisecond')
		FROM picked
		WHERE ob.id = picked.id
		RETURNING ob.id, ob.event_id, ob.event_type, ob.partition_key, ob.payload,
		          ob.created_at, ob.published_at, ob.publish_attempts, ob.last_error,
		          ob.next_attempt_at, ob.locked_until, ob.dead_lettered_at
	`, limit, leaseMS).Scan(ctx, &tableRows)
	if err != nil {
		r.logIfInfraErr("ClaimPending", err)

		return nil, err
	}

	sort.Slice(tableRows, func(i, j int) bool {
		return tableRows[i].CreatedAt.Before(tableRows[j].CreatedAt)
	})

	out := make([]models.EventOutboxRow, len(tableRows))
	for i, row := range tableRows {
		out[i] = row.ToDomain()
	}

	return out, nil
}

func (r pgRepository) MarkPublished(ctx context.Context, id string, publishedAt time.Time) error {
	res, err := r.db.NewUpdate().
		Model((*models.EventOutboxTable)(nil)).
		Set("published_at = ?, locked_until = NULL", publishedAt).
		Where("id = ? AND published_at IS NULL", id).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("MarkPublished", err)

		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return constants.ErrNotFound
	}

	return nil
}

func (r pgRepository) RecordPublishFailure(ctx context.Context, id, errMsg string) error {
	maxBackoffSecs := int(constants.OutboxMaxBackoff.Seconds())
	_, err := r.db.NewUpdate().
		Model((*models.EventOutboxTable)(nil)).
		Set("publish_attempts = publish_attempts + 1").
		Set("last_error = ?", errMsg).
		Set("locked_until = NULL").
		Set("next_attempt_at = now() + (LEAST(?, POWER(2, LEAST(publish_attempts, 10)))::int * interval '1 second')", maxBackoffSecs).
		Set("dead_lettered_at = CASE WHEN publish_attempts + 1 >= ? THEN now() ELSE dead_lettered_at END", constants.OutboxMaxPublishAttempts).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("RecordPublishFailure", err)

		return err
	}

	return nil
}

func (r pgRepository) PrunePublished(ctx context.Context, olderThan time.Time) (int64, error) {
	res, err := r.db.NewDelete().
		Model((*models.EventOutboxTable)(nil)).
		Where("published_at IS NOT NULL AND published_at < ?", olderThan).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("PrunePublished", err)

		return 0, err
	}
	n, _ := res.RowsAffected()

	return n, nil
}

func (r pgRepository) logIfInfraErr(op string, err error) {
	if err == nil {
		return
	}
	r.log.Error("outbox repository", "op", op, "err", err)
}
