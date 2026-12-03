package repository

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	outboxrepo "github.com/wichat/wichat/backend/ms-chat/internal/outbox/repository"
	"github.com/wichat/wichat/backend/ms-chat/pkg/constants"
	pgErr "github.com/wichat/wichat/backend/ms-chat/pkg/db"
	"github.com/wichat/wichat/backend/ms-chat/pkg/token"
	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// PgRepository persists channel messages and reactions.
type PgRepository interface {
	ListByChannel(ctx context.Context, channelID string, limit int, beforeChannelSeq, afterChannelSeq int64) ([]models.MessageWithAuthor, bool, error)
	ListUpdatedAfter(ctx context.Context, channelID string, limit int, updatedAfter time.Time) ([]models.MessageWithAuthor, bool, error)
	ListPinnedByChannel(ctx context.Context, channelID string) ([]models.MessageWithAuthor, error)
	FindByPublicIDInChannel(ctx context.Context, channelID, publicID string) (models.MessageWithAuthor, error)
	FindByClientMsgIDInChannel(ctx context.Context, channelID, authorID, clientMsgID string) (models.MessageWithAuthor, error)
	Insert(ctx context.Context, channelID, authorID, body string, replyToID *string, createdAt time.Time) (models.Message, error)
	InsertWithOutbox(ctx context.Context, in *models.InsertMessageWithOutboxInput) (models.Message, error)
	UpdateBody(ctx context.Context, channelID, publicID, authorID, body string, editedAt time.Time) (models.MessageWithAuthor, error)
	UpdateBodyWithOutbox(ctx context.Context, in *models.UpdateMessageBodyWithOutboxInput) (models.MessageWithAuthor, error)
	DeleteByID(ctx context.Context, id string) error
	DeleteByPublicID(ctx context.Context, channelID, publicID string) error
	DeleteByPublicIDWithOutbox(ctx context.Context, in *models.DeleteMessageWithOutboxInput) error
	ToggleReaction(ctx context.Context, messageID, userID, emoji string, now time.Time) ([]models.MessageReactionSummary, error)
	ToggleReactionWithOutbox(ctx context.Context, in *models.ToggleReactionWithOutboxInput) ([]models.MessageReactionSummary, error)
	SetPinned(ctx context.Context, channelID, publicID, userID string, pinned bool, now time.Time) (models.MessageWithAuthor, error)
	SetPinnedWithOutbox(ctx context.Context, in *models.SetPinnedWithOutboxInput) (models.MessageWithAuthor, error)
	FindLastMessageTimeByAuthor(ctx context.Context, channelID, authorID string) (*time.Time, error)
	ListLatestByChannelPublicIDs(ctx context.Context, channelPublicIDs []string) ([]models.ChannelLastMessageRow, error)
	InsertAttachment(ctx context.Context, att models.MessageAttachmentRow) error
	ListOrphanAttachments(ctx context.Context, olderThan time.Time, limit int) ([]models.MessageAttachmentRow, error)
	DeleteAttachmentByID(ctx context.Context, id string) error
}

type pgRepository struct {
	db     *bun.DB
	outbox outboxrepo.PgRepository
	log    logger.Logger
	kr     *wicrypto.Keyring
}

// NewPgRepository constructs a Postgres message store.
func NewPgRepository(db *bun.DB, outbox outboxrepo.PgRepository, log logger.Logger) PgRepository {
	return pgRepository{db: db, outbox: outbox, log: log}
}

// NewPgRepositoryWithKeyring constructs a Postgres message store with transparent AEAD encryption.
func NewPgRepositoryWithKeyring(db *bun.DB, outbox outboxrepo.PgRepository, log logger.Logger, kr *wicrypto.Keyring) PgRepository {
	return pgRepository{db: db, outbox: outbox, log: log, kr: kr}
}

func (r pgRepository) encryptBody(channelID, publicID, plaintext string) (string, error) {
	if r.kr == nil || plaintext == "" {
		return plaintext, nil
	}
	return r.kr.EncryptString(plaintext, "messages.body:"+channelID+":"+publicID)
}

func (r pgRepository) decryptBody(channelID, publicID, stored string) string {
	if r.kr == nil || stored == "" {
		return stored
	}
	plain, _, err := r.kr.DecryptOrPlaintext(stored, "messages.body:"+channelID+":"+publicID)
	if err != nil {
		if r.log != nil {
			r.log.Error("message body decrypt failed", "channel_id", channelID, "message_id", publicID, "err", err)
		}
		return stored
	}
	return plain
}

func (r pgRepository) baseMessageSelect(rows *[]models.MessageListRow) *bun.SelectQuery {
	return r.db.NewSelect().Model(rows).
		ColumnExpr("m.id, m.public_id, m.channel_id, COALESCE(m.author_id::text, '') AS author_id, m.client_msg_id, m.reply_to_id, m.channel_seq, m.body, m.created_at, m.edited_at, m.updated_at, m.deleted_at, m.is_pinned, m.pinned_at, m.pinned_by").
		ColumnExpr("COALESCE(u.display_name, 'Deleted User') AS author_display_name, COALESCE(u.avatar_url, '') AS author_avatar_url").
		ColumnExpr("rm.public_id AS reply_public_id, COALESCE(rm.author_id::text, '') AS reply_author_id, COALESCE(ru.display_name, 'Deleted User') AS reply_author_name, rm.body AS reply_body").
		Join("LEFT JOIN users AS u ON u.id = m.author_id").
		Join("LEFT JOIN messages AS rm ON rm.id = m.reply_to_id AND rm.deleted_at IS NULL").
		Join("LEFT JOIN users AS ru ON ru.id = rm.author_id")
}

func (r pgRepository) loadReactionsByMessageIDs(ctx context.Context, messageIDs []string) (map[string][]models.MessageReactionSummary, error) {
	out := make(map[string][]models.MessageReactionSummary)
	if len(messageIDs) == 0 {
		return out, nil
	}

	var rows []models.MessageReactionRow
	if err := r.db.NewSelect().Model(&rows).
		Where("mr.message_id IN (?)", bun.List(messageIDs)).
		OrderExpr("mr.created_at ASC").
		Scan(ctx); err != nil {
		return nil, err
	}

	byMsgEmoji := make(map[string]map[string]*models.MessageReactionSummary)
	order := make(map[string][]string)
	for _, row := range rows {
		m, ok := byMsgEmoji[row.MessageID]
		if !ok {
			m = make(map[string]*models.MessageReactionSummary)
			byMsgEmoji[row.MessageID] = m
		}
		summary, exists := m[row.Emoji]
		if !exists {
			summary = &models.MessageReactionSummary{Emoji: row.Emoji}
			m[row.Emoji] = summary
			order[row.MessageID] = append(order[row.MessageID], row.Emoji)
		}
		summary.Count++
		summary.UserIDs = append(summary.UserIDs, row.UserID)
	}

	for msgID, emojis := range order {
		list := make([]models.MessageReactionSummary, 0, len(emojis))
		for _, emoji := range emojis {
			list = append(list, *byMsgEmoji[msgID][emoji])
		}
		out[msgID] = list
	}

	return out, nil
}

func (r pgRepository) hydrateRows(ctx context.Context, rows []models.MessageListRow) ([]models.MessageWithAuthor, error) {
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	reactionsMap, err := r.loadReactionsByMessageIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]models.MessageWithAuthor, len(rows))
	for i, row := range rows {
		if row.ReplyPublicID != nil && *row.ReplyPublicID != "" && row.ReplyBody != nil && *row.ReplyBody != "" {
			plainReply := r.decryptBody(row.ChannelID, *row.ReplyPublicID, *row.ReplyBody)
			row.ReplyBody = &plainReply
		}
		item := row.ToMessageWithAuthor()
		item.Body = r.decryptBody(item.ChannelID, item.PublicID, item.Body)
		item.Reactions = reactionsMap[row.ID]
		out[i] = item
	}

	return out, nil
}

func (r pgRepository) ListByChannel(
	ctx context.Context,
	channelID string,
	limit int,
	beforeChannelSeq, afterChannelSeq int64,
) ([]models.MessageWithAuthor, bool, error) {
	if afterChannelSeq > 0 {
		return r.listAfterChannelSeq(ctx, channelID, limit, afterChannelSeq)
	}

	var rows []models.MessageListRow
	q := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.deleted_at IS NULL", channelID).
		OrderExpr("m.channel_seq DESC, m.id DESC").
		Limit(int64(limit + 1))
	if beforeChannelSeq > 0 {
		q = q.Where("m.channel_seq < ?", beforeChannelSeq)
	}

	if err := q.Scan(ctx); err != nil {
		r.logIfInfraErr("ListByChannel", err)

		return nil, false, err
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	hydrated, err := r.hydrateRows(ctx, rows)
	if err != nil {
		r.logIfInfraErr("ListByChannel.hydrate", err)

		return nil, false, err
	}

	out := make([]models.MessageWithAuthor, len(hydrated))
	for i, item := range hydrated {
		out[len(hydrated)-1-i] = item
	}

	return out, hasMore, nil
}

func (r pgRepository) listAfterChannelSeq(ctx context.Context, channelID string, limit int, afterChannelSeq int64) ([]models.MessageWithAuthor, bool, error) {
	var rows []models.MessageListRow
	err := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.deleted_at IS NULL AND m.channel_seq > ?", channelID, afterChannelSeq).
		OrderExpr("m.channel_seq ASC, m.id ASC").
		Limit(int64(limit + 1)).
		Scan(ctx)
	if err != nil {
		r.logIfInfraErr("listAfterChannelSeq", err)

		return nil, false, err
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	hydrated, err := r.hydrateRows(ctx, rows)
	if err != nil {
		return nil, false, err
	}

	return hydrated, hasMore, nil
}

func (r pgRepository) ListUpdatedAfter(ctx context.Context, channelID string, limit int, updatedAfter time.Time) ([]models.MessageWithAuthor, bool, error) {
	var rows []models.MessageListRow
	err := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.updated_at > ?", channelID, updatedAfter).
		OrderExpr("m.updated_at ASC, m.id ASC").
		Limit(int64(limit + 1)).
		Scan(ctx)
	if err != nil {
		r.logIfInfraErr("ListUpdatedAfter", err)

		return nil, false, err
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	hydrated, err := r.hydrateRows(ctx, rows)
	if err != nil {
		return nil, false, err
	}

	return hydrated, hasMore, nil
}

func (r pgRepository) ListPinnedByChannel(ctx context.Context, channelID string) ([]models.MessageWithAuthor, error) {
	var rows []models.MessageListRow
	if err := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.deleted_at IS NULL AND m.is_pinned = true", channelID).
		OrderExpr("m.pinned_at DESC, m.created_at DESC").
		Scan(ctx); err != nil {
		r.logIfInfraErr("ListPinnedByChannel", err)

		return nil, err
	}

	out, err := r.hydrateRows(ctx, rows)
	if err != nil {
		r.logIfInfraErr("ListPinnedByChannel.hydrate", err)

		return nil, err
	}

	return out, nil
}

func (r pgRepository) FindByPublicIDInChannel(ctx context.Context, channelID, publicID string) (models.MessageWithAuthor, error) {
	var rows []models.MessageListRow
	if err := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.public_id = ? AND m.deleted_at IS NULL", channelID, publicID).
		Limit(1).
		Scan(ctx); err != nil {
		r.logIfInfraErr("FindByPublicIDInChannel", err)

		return models.MessageWithAuthor{}, err
	}
	if len(rows) == 0 {
		return models.MessageWithAuthor{}, constants.ErrNotFound
	}

	hydrated, err := r.hydrateRows(ctx, rows)
	if err != nil {
		r.logIfInfraErr("FindByPublicIDInChannel.hydrate", err)

		return models.MessageWithAuthor{}, err
	}

	return hydrated[0], nil
}

func (r pgRepository) FindByClientMsgIDInChannel(ctx context.Context, channelID, authorID, clientMsgID string) (models.MessageWithAuthor, error) {
	var rows []models.MessageListRow
	err := r.baseMessageSelect(&rows).
		Where("m.channel_id = ? AND m.author_id = ? AND m.client_msg_id = ? AND m.deleted_at IS NULL", channelID, authorID, clientMsgID).
		Limit(1).
		Scan(ctx)
	if err != nil {
		r.logIfInfraErr("FindByClientMsgIDInChannel", err)

		return models.MessageWithAuthor{}, err
	}
	if len(rows) == 0 {
		return models.MessageWithAuthor{}, constants.ErrNotFound
	}

	hydrated, err := r.hydrateRows(ctx, rows)
	if err != nil {
		r.logIfInfraErr("FindByClientMsgIDInChannel.hydrate", err)

		return models.MessageWithAuthor{}, err
	}

	return hydrated[0], nil
}

func (r pgRepository) Insert(ctx context.Context, channelID, authorID, body string, replyToID *string, createdAt time.Time) (models.Message, error) {
	for range 5 {
		id, err := token.NewID()
		if err != nil {
			return models.Message{}, err
		}
		publicID, err := token.NewPublicID()
		if err != nil {
			return models.Message{}, err
		}

		storedBody, err := r.encryptBody(channelID, publicID, body)
		if err != nil {
			return models.Message{}, err
		}
		row := models.MessageRowFrom(models.Message{
			ID: id, PublicID: publicID, ChannelID: channelID, AuthorID: authorID,
			ReplyToID: replyToID, Body: storedBody, CreatedAt: createdAt,
		})
		_, err = r.db.NewInsert().Model(&row).Exec(ctx)
		if err == nil {
			msg := row.ToModel()
			msg.Body = body
			return msg, nil
		}
		if errors.Is(pgErr.MapUnique(err), constants.ErrConflict) {
			continue
		}

		r.logIfInfraErr("Insert", err)

		return models.Message{}, err
	}

	return models.Message{}, constants.ErrConflict
}

func (r pgRepository) UpdateBody(ctx context.Context, channelID, publicID, authorID, body string, editedAt time.Time) (models.MessageWithAuthor, error) {
	storedBody, err := r.encryptBody(channelID, publicID, body)
	if err != nil {
		return models.MessageWithAuthor{}, err
	}
	res, err := r.db.NewUpdate().
		Model((*models.MessageRow)(nil)).
		Set("body = ?", storedBody).
		Set("edited_at = ?", editedAt).
		Where("channel_id = ? AND public_id = ? AND author_id = ?", channelID, publicID, authorID).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("UpdateBody", err)

		return models.MessageWithAuthor{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return models.MessageWithAuthor{}, constants.ErrNotFound
	}

	return r.FindByPublicIDInChannel(ctx, channelID, publicID)
}

func (r pgRepository) UpdateBodyWithOutbox(ctx context.Context, in *models.UpdateMessageBodyWithOutboxInput) (models.MessageWithAuthor, error) {
	if in == nil {
		return models.MessageWithAuthor{}, errors.New("update message input required")
	}

	storedBody, err := r.encryptBody(in.ChannelID, in.PublicID, in.Body)
	if err != nil {
		return models.MessageWithAuthor{}, err
	}

	err = r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().
			Model((*models.MessageRow)(nil)).
			Set("body = ?", storedBody).
			Set("edited_at = ?", in.EditedAt).
			Set("updated_at = ?", in.EditedAt).
			Where("channel_id = ? AND public_id = ? AND author_id = ? AND deleted_at IS NULL", in.ChannelID, in.PublicID, in.AuthorID).
			Exec(ctx)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return constants.ErrNotFound
		}

		return r.outbox.InsertInTx(ctx, tx, in.Outbox)
	})
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return models.MessageWithAuthor{}, constants.ErrNotFound
		}
		r.logIfInfraErr("UpdateBodyWithOutbox", err)

		return models.MessageWithAuthor{}, err
	}

	return r.FindByPublicIDInChannel(ctx, in.ChannelID, in.PublicID)
}

func (r pgRepository) DeleteByID(ctx context.Context, id string) error {
	_, err := r.db.NewDelete().
		Model((*models.MessageRow)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("DeleteByID", err)

		return err
	}

	return nil
}

func (r pgRepository) DeleteByPublicID(ctx context.Context, channelID, publicID string) error {
	res, err := r.db.NewDelete().
		Model((*models.MessageRow)(nil)).
		Where("channel_id = ? AND public_id = ?", channelID, publicID).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("DeleteByPublicID", err)

		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return constants.ErrNotFound
	}

	return nil
}

func (r pgRepository) DeleteByPublicIDWithOutbox(ctx context.Context, in *models.DeleteMessageWithOutboxInput) error {
	if in == nil {
		return errors.New("delete message input required")
	}

	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		deletedAt := in.DeletedAt
		if deletedAt.IsZero() {
			deletedAt = time.Now().UTC()
		}
		q := tx.NewUpdate().
			Model((*models.MessageRow)(nil)).
			Set("deleted_at = ?", deletedAt).
			Set("updated_at = ?", deletedAt).
			Where("channel_id = ? AND public_id = ? AND deleted_at IS NULL", in.ChannelID, in.PublicID)
		if in.DeletedBy != "" {
			q = q.Set("deleted_by = ?", in.DeletedBy)
		}
		res, err := q.Exec(ctx)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return constants.ErrNotFound
		}

		return r.outbox.InsertInTx(ctx, tx, in.Outbox)
	})
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return constants.ErrNotFound
		}
		r.logIfInfraErr("DeleteByPublicIDWithOutbox", err)

		return err
	}

	return nil
}

func (r pgRepository) ToggleReaction(ctx context.Context, messageID, userID, emoji string, now time.Time) ([]models.MessageReactionSummary, error) {
	res, err := r.db.NewDelete().
		Model((*models.MessageReactionRow)(nil)).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Exec(ctx)
	if err != nil {
		r.logIfInfraErr("ToggleReaction.delete", err)

		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		id, err := token.NewID()
		if err != nil {
			return nil, err
		}
		row := models.MessageReactionRow{
			ID:        id,
			MessageID: messageID,
			UserID:    userID,
			Emoji:     emoji,
			CreatedAt: now,
		}
		if _, err := r.db.NewInsert().Model(&row).On("CONFLICT (message_id, user_id, emoji) DO NOTHING").Exec(ctx); err != nil {
			r.logIfInfraErr("ToggleReaction.insert", err)

			return nil, err
		}
	}

	m, err := r.loadReactionsByMessageIDs(ctx, []string{messageID})
	if err != nil {
		r.logIfInfraErr("ToggleReaction.load", err)

		return nil, err
	}

	return m[messageID], nil
}

func (r pgRepository) ToggleReactionWithOutbox(ctx context.Context, in *models.ToggleReactionWithOutboxInput) ([]models.MessageReactionSummary, error) {
	if in == nil {
		return nil, errors.New("toggle reaction input required")
	}

	var reactions []models.MessageReactionSummary
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var toggleErr error
		reactions, toggleErr = r.toggleReactionInTx(ctx, tx, in.MessageID, in.UserID, in.Emoji, in.Now)
		if toggleErr != nil {
			return toggleErr
		}

		return r.outbox.InsertInTx(ctx, tx, in.Outbox)
	})
	if err != nil {
		r.logIfInfraErr("ToggleReactionWithOutbox", err)

		return nil, err
	}

	return reactions, nil
}

func (r pgRepository) toggleReactionInTx(ctx context.Context, tx bun.Tx, messageID, userID, emoji string, now time.Time) ([]models.MessageReactionSummary, error) {
	res, err := tx.NewDelete().
		Model((*models.MessageReactionRow)(nil)).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		id, err := token.NewID()
		if err != nil {
			return nil, err
		}
		row := models.MessageReactionRow{
			ID:        id,
			MessageID: messageID,
			UserID:    userID,
			Emoji:     emoji,
			CreatedAt: now,
		}
		if _, err := tx.NewInsert().Model(&row).On("CONFLICT (message_id, user_id, emoji) DO NOTHING").Exec(ctx); err != nil {
			return nil, err
		}
	}

	m, err := r.loadReactionsByMessageIDsInTx(ctx, tx, []string{messageID})
	if err != nil {
		return nil, err
	}

	return m[messageID], nil
}

func (r pgRepository) loadReactionsByMessageIDsInTx(ctx context.Context, tx bun.Tx, messageIDs []string) (map[string][]models.MessageReactionSummary, error) {
	out := make(map[string][]models.MessageReactionSummary)
	if len(messageIDs) == 0 {
		return out, nil
	}

	var rows []models.MessageReactionRow
	if err := tx.NewSelect().Model(&rows).
		Where("mr.message_id IN (?)", bun.List(messageIDs)).
		OrderExpr("mr.created_at ASC").
		Scan(ctx); err != nil {
		return nil, err
	}

	byMsgEmoji := make(map[string]map[string]*models.MessageReactionSummary)
	order := make(map[string][]string)
	for _, row := range rows {
		m, ok := byMsgEmoji[row.MessageID]
		if !ok {
			m = make(map[string]*models.MessageReactionSummary)
			byMsgEmoji[row.MessageID] = m
		}
		summary, exists := m[row.Emoji]
		if !exists {
			summary = &models.MessageReactionSummary{Emoji: row.Emoji}
			m[row.Emoji] = summary
			order[row.MessageID] = append(order[row.MessageID], row.Emoji)
		}
		summary.Count++
		summary.UserIDs = append(summary.UserIDs, row.UserID)
	}

	for msgID, emojis := range order {
		list := make([]models.MessageReactionSummary, 0, len(emojis))
		for _, emoji := range emojis {
			list = append(list, *byMsgEmoji[msgID][emoji])
		}
		out[msgID] = list
	}

	return out, nil
}

func (r pgRepository) SetPinned(ctx context.Context, channelID, publicID, userID string, pinned bool, now time.Time) (models.MessageWithAuthor, error) {
	q := r.db.NewUpdate().
		Model((*models.MessageRow)(nil)).
		Set("is_pinned = ?", pinned).
		Where("channel_id = ? AND public_id = ?", channelID, publicID)
	if pinned {
		q = q.Set("pinned_at = ?", now).Set("pinned_by = ?", userID)
	} else {
		q = q.Set("pinned_at = NULL").Set("pinned_by = NULL")
	}

	res, err := q.Exec(ctx)
	if err != nil {
		r.logIfInfraErr("SetPinned", err)

		return models.MessageWithAuthor{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return models.MessageWithAuthor{}, constants.ErrNotFound
	}

	return r.FindByPublicIDInChannel(ctx, channelID, publicID)
}

func (r pgRepository) SetPinnedWithOutbox(ctx context.Context, in *models.SetPinnedWithOutboxInput) (models.MessageWithAuthor, error) {
	if in == nil {
		return models.MessageWithAuthor{}, errors.New("set pinned input required")
	}

	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		q := tx.NewUpdate().
			Model((*models.MessageRow)(nil)).
			Set("is_pinned = ?", in.Pinned).
			Set("updated_at = ?", in.Now).
			Where("channel_id = ? AND public_id = ? AND deleted_at IS NULL", in.ChannelID, in.PublicID)
		if in.Pinned {
			q = q.Set("pinned_at = ?", in.Now).Set("pinned_by = ?", in.UserID)
		} else {
			q = q.Set("pinned_at = NULL").Set("pinned_by = NULL")
		}

		res, err := q.Exec(ctx)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return constants.ErrNotFound
		}

		return r.outbox.InsertInTx(ctx, tx, in.Outbox)
	})
	if err != nil {
		if errors.Is(err, constants.ErrNotFound) {
			return models.MessageWithAuthor{}, constants.ErrNotFound
		}
		r.logIfInfraErr("SetPinnedWithOutbox", err)

		return models.MessageWithAuthor{}, err
	}

	return r.FindByPublicIDInChannel(ctx, in.ChannelID, in.PublicID)
}

func (r pgRepository) FindLastMessageTimeByAuthor(ctx context.Context, channelID, authorID string) (*time.Time, error) {
	var createdAt time.Time
	err := r.db.NewSelect().
		TableExpr("messages").
		Column("created_at").
		Where("channel_id = ? AND author_id = ?", channelID, authorID).
		OrderExpr("created_at DESC").
		Limit(1).
		Scan(ctx, &createdAt)
	if err != nil {
		if errors.Is(pgErr.MapNotFound(err), constants.ErrNotFound) {
			return nil, nil
		}
		r.logIfInfraErr("FindLastMessageTimeByAuthor", err)

		return nil, err
	}

	return &createdAt, nil
}

func (r pgRepository) InsertWithOutbox(ctx context.Context, in *models.InsertMessageWithOutboxInput) (models.Message, error) {
	if in == nil {
		return models.Message{}, errors.New("insert message input required")
	}

	if in.ID == "" || in.PublicID == "" {
		return models.Message{}, errors.New("message id and public_id required")
	}

	var inserted models.Message
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var mentionRows []models.MessageMentionRow
		if len(in.MentionedUserIDs) > 0 {
			var groupID string
			if err := tx.NewSelect().TableExpr("channels").
				ColumnExpr("group_id").
				Where("id = ?", in.ChannelID).
				Scan(ctx, &groupID); err != nil {
				return err
			}
			mentionRows = make([]models.MessageMentionRow, 0, len(in.MentionedUserIDs))
			for _, uid := range in.MentionedUserIDs {
				if uid == "" || uid == in.AuthorID {
					continue
				}
				mentionRows = append(mentionRows, models.MessageMentionRow{
					MessageID:       in.ID,
					GroupID:         groupID,
					ChannelID:       in.ChannelID,
					MentionedUserID: uid,
					AuthorID:        in.AuthorID,
					CreatedAt:       in.CreatedAt,
				})
			}
		}

		channelSeq, err := r.nextChannelSeq(ctx, tx, in.ChannelID)
		if err != nil {
			return err
		}

		storedBody, err := r.encryptBody(in.ChannelID, in.PublicID, in.Body)
		if err != nil {
			return err
		}
		row := models.MessageRowFrom(models.Message{
			ID: in.ID, PublicID: in.PublicID, ChannelID: in.ChannelID, AuthorID: in.AuthorID,
			ClientMsgID: in.ClientMsgID, ReplyToID: in.ReplyToID, ChannelSeq: channelSeq, Body: storedBody, CreatedAt: in.CreatedAt,
		})
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		if in.BuildOutbox == nil {
			return errors.New("build outbox required")
		}
		outbox, err := in.BuildOutbox(channelSeq)
		if err != nil {
			return err
		}
		if err := r.outbox.InsertInTx(ctx, tx, outbox); err != nil {
			return err
		}

		if len(mentionRows) > 0 {
			if _, err := tx.NewInsert().Model(&mentionRows).Exec(ctx); err != nil {
				return err
			}
		}

		inserted = row.ToModel()
		inserted.Body = in.Body

		return nil
	})
	if err == nil {
		return inserted, nil
	}
	if errors.Is(pgErr.MapUnique(err), constants.ErrConflict) {
		return models.Message{}, constants.ErrConflict
	}
	r.logIfInfraErr("InsertWithOutbox", err)

	return models.Message{}, err
}

func (r pgRepository) nextChannelSeq(ctx context.Context, tx bun.Tx, channelID string) (int64, error) {
	var channelSeq int64
	err := tx.NewRaw(
		`UPDATE channels SET message_seq = message_seq + 1 WHERE id = ? RETURNING message_seq`,
		channelID,
	).Scan(ctx, &channelSeq)
	if err != nil {
		r.logIfInfraErr("nextChannelSeq", err)

		return 0, err
	}

	return channelSeq, nil
}

func (r pgRepository) logIfInfraErr(op string, err error) {
	if err == nil {
		return
	}
	r.log.Error("message repository", "op", op, "err", err)
}

func (r pgRepository) ListLatestByChannelPublicIDs(ctx context.Context, channelPublicIDs []string) ([]models.ChannelLastMessageRow, error) {
	if len(channelPublicIDs) == 0 {
		return nil, nil
	}

	var rows []models.ChannelLastMessageRow
	err := r.db.NewSelect().
		TableExpr("messages AS m").
		ColumnExpr("DISTINCT ON (c.public_id) m.public_id, m.channel_id::text AS channel_id, c.public_id AS channel_public_id, COALESCE(m.author_id::text, '') AS sender_public_id, m.body, m.created_at").
		Join("JOIN channels AS c ON c.id = m.channel_id").
		Where("c.public_id IN (?) AND m.deleted_at IS NULL", bun.List(channelPublicIDs)).
		OrderExpr("c.public_id, m.channel_seq DESC, m.id DESC").
		Scan(ctx, &rows)
	if err != nil {
		r.logIfInfraErr("ListLatestByChannelPublicIDs", err)

		return nil, err
	}

	for i := range rows {
		rows[i].Body = r.decryptBody(rows[i].ChannelID, rows[i].PublicID, rows[i].Body)
	}

	return rows, nil
}

func (r pgRepository) InsertAttachment(ctx context.Context, att models.MessageAttachmentRow) error {
	_, err := r.db.NewInsert().Model(&att).Exec(ctx)
	if err != nil {
		r.logIfInfraErr("InsertAttachment", err)
	}
	return err
}

func (r pgRepository) ListOrphanAttachments(ctx context.Context, olderThan time.Time, limit int) ([]models.MessageAttachmentRow, error) {
	if limit <= 0 {
		limit = 100
	}
	var rows []models.MessageAttachmentRow
	err := r.db.NewSelect().Model(&rows).
		Where("message_id IS NULL AND created_at < ?", olderThan).
		OrderExpr("created_at ASC").
		Limit(int64(limit)).
		Scan(ctx)
	if err != nil {
		r.logIfInfraErr("ListOrphanAttachments", err)
		return nil, err
	}
	return rows, nil
}

func (r pgRepository) DeleteAttachmentByID(ctx context.Context, id string) error {
	_, err := r.db.NewDelete().Model((*models.MessageAttachmentRow)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		r.logIfInfraErr("DeleteAttachmentByID", err)
	}
	return err
}
