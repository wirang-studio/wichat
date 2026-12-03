package repository

import (
	"context"
	"strings"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// PgRepository provides Postgres FTS fallback when Elasticsearch is unavailable.
type PgRepository interface {
	SearchMessagesFTS(ctx context.Context, groupPublicID, query string, channelPublicIDs []string, limit int) ([]models.MessageSearchHit, error)
}

type pgRepository struct {
	db  *bun.DB
	log logger.Logger
}

// NewPgRepository constructs a Postgres search fallback repository.
func NewPgRepository(db *bun.DB, log logger.Logger) PgRepository {
	if db == nil {
		return nil
	}

	return pgRepository{db: db, log: log}
}

func (r pgRepository) SearchMessagesFTS(
	ctx context.Context,
	groupPublicID, query string,
	channelPublicIDs []string,
	limit int,
) ([]models.MessageSearchHit, error) {
	query = strings.TrimSpace(query)
	if groupPublicID == "" || query == "" || len(channelPublicIDs) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}

	type row struct {
		MessagePublicID string    `bun:"message_public_id"`
		ChannelPublicID string    `bun:"channel_public_id"`
		Body            string    `bun:"body"`
		AuthorName      string    `bun:"author_name"`
		CreatedAt       time.Time `bun:"created_at"`
	}

	var rows []row
	err := r.db.NewSelect().
		TableExpr("messages AS m").
		ColumnExpr("m.public_id AS message_public_id").
		ColumnExpr("c.public_id AS channel_public_id").
		ColumnExpr("m.body AS body").
		ColumnExpr("COALESCE(u.display_name, 'Deleted User') AS author_name").
		ColumnExpr("m.created_at AS created_at").
		Join("JOIN channels AS c ON c.id = m.channel_id").
		Join("JOIN groups AS g ON g.id = c.group_id").
		Join("LEFT JOIN users AS u ON u.id = m.author_id").
		Where("g.public_id = ?", groupPublicID).
		Where("c.public_id = ANY(?)", pgdialect.Array(channelPublicIDs)).
		Where("m.deleted_at IS NULL").
		Where("to_tsvector('simple', m.body) @@ plainto_tsquery('simple', ?)", query).
		OrderExpr("m.created_at DESC").
		Limit(int64(limit)).
		Scan(ctx, &rows)
	if err != nil {
		if r.log != nil {
			r.log.Error("search pg fts failed", "err", err)
		}

		return nil, err
	}

	out := make([]models.MessageSearchHit, len(rows))
	for i, item := range rows {
		out[i] = models.MessageSearchHit{
			MessageID:         item.MessagePublicID,
			GroupID:           groupPublicID,
			ChannelID:         item.ChannelPublicID,
			BodyPreview:       item.Body,
			AuthorDisplayName: item.AuthorName,
			CreatedAt:         item.CreatedAt.UTC().Format(time.RFC3339Nano),
		}
	}

	return out, nil
}
