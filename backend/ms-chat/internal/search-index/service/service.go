package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	searchrepo "github.com/wichat/wichat/backend/ms-chat/internal/search/repository"
	chatEvents "github.com/wichat/wichat/backend/wi-shared/chat-events"
	"github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// Service owns search indexing use cases.
type Service interface {
	EnsureIndex(ctx context.Context) error
	IndexKafkaValue(ctx context.Context, value []byte) error
	IndexKafkaBatch(ctx context.Context, values [][]byte) (poison []int, err error)
	BackfillMessages(ctx context.Context, src searchrepo.PgRepository, batchSize int) (int, error)
}

type service struct {
	repo searchrepo.EsRepository
	log  logger.Logger
}

// NewService builds search indexing use cases.
func NewService(repo searchrepo.EsRepository, log logger.Logger) Service {
	return service{repo: repo, log: log}
}

var errInvalidEventPayload = errors.New("invalid event payload")

func (s service) EnsureIndex(ctx context.Context) error {
	if s.repo == nil {
		return nil
	}

	return s.repo.EnsureIndex(ctx)
}

func (s service) IndexKafkaValue(ctx context.Context, value []byte) error {
	if s.repo == nil {
		return nil
	}

	op, err := parseKafkaOp(value)
	if err != nil {
		return err
	}
	if op == nil {
		return nil
	}

	switch op.Kind {
	case elasticsearch.BulkOpIndexMessage:
		return s.repo.IndexMessageCreated(ctx, *op.Message)
	case elasticsearch.BulkOpIndexAttachment:
		return s.repo.IndexAttachmentCreated(ctx, *op.Attachment)
	case elasticsearch.BulkOpDeleteMessage:
		return s.repo.DeleteMessage(ctx, op.MessageID)
	default:
		return nil
	}
}

func (s service) IndexKafkaBatch(ctx context.Context, values [][]byte) (poison []int, err error) {
	if s.repo == nil || len(values) == 0 {
		return nil, nil
	}

	ops := make([]elasticsearch.BulkOp, 0, len(values))
	for i, val := range values {
		op, parseErr := parseKafkaOp(val)
		if parseErr != nil {
			poison = append(poison, i)
			continue
		}
		if op != nil {
			ops = append(ops, *op)
		}
	}
	if len(ops) == 0 {
		return poison, nil
	}

	return poison, s.repo.Bulk(ctx, ops)
}

func (s service) BackfillMessages(ctx context.Context, src searchrepo.PgRepository, batchSize int) (int, error) {
	if s.repo == nil || src == nil {
		return 0, nil
	}
	if err := s.repo.EnsureIndex(ctx); err != nil {
		return 0, err
	}
	if batchSize <= 0 {
		batchSize = 200
	}

	var afterID string
	total := 0
	for {
		rows, err := src.ListMessagesForBackfill(ctx, afterID, batchSize)
		if err != nil {
			return total, err
		}
		if len(rows) == 0 {
			return total, nil
		}

		ops := make([]elasticsearch.BulkOp, 0, len(rows))
		for _, row := range rows {
			afterID = row.RowID
			if row.MessagePublicID == "" {
				continue
			}
			doc := elasticsearch.MessageDoc{
				DocKind:           elasticsearch.DocKindMessage,
				MessageID:         row.MessagePublicID,
				GroupID:           row.GroupPublicID,
				ChannelID:         row.ChannelPublicID,
				AuthorID:          row.AuthorID,
				AuthorDisplayName: row.AuthorDisplayName,
				Body:              row.Body,
				CreatedAt:         row.CreatedAt.UTC().Format(time.RFC3339Nano),
			}
			ops = append(ops, elasticsearch.BulkOp{
				Kind:    elasticsearch.BulkOpIndexMessage,
				Message: &doc,
			})
		}
		if len(ops) > 0 {
			if err := s.repo.Bulk(ctx, ops); err != nil {
				return total, err
			}
			total += len(ops)
		}
		if len(rows) < batchSize {
			return total, nil
		}
	}
}

func parseKafkaOp(value []byte) (*elasticsearch.BulkOp, error) {
	normalized, err := chatEvents.NormalizePayload(value)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
	}

	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(normalized, &head); err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
	}

	switch strings.TrimSpace(head.Type) {
	case chatEvents.TypeMessageCreated:
		var ev chatEvents.MessageCreated
		if err := json.Unmarshal(normalized, &ev); err != nil {
			return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
		}
		return buildMessageOp(ev.GroupID, ev.ChannelID, ev.Message)
	case chatEvents.TypeMessageUpdated:
		var ev chatEvents.MessageUpdated
		if err := json.Unmarshal(normalized, &ev); err != nil {
			return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
		}
		return buildMessageOp(ev.GroupID, ev.ChannelID, ev.Message)
	case chatEvents.TypeAttachmentCreated:
		var ev chatEvents.AttachmentCreated
		if err := json.Unmarshal(normalized, &ev); err != nil {
			return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
		}
		if ev.AttachmentID == "" {
			return nil, fmt.Errorf("%w: missing attachment id in event", errInvalidEventPayload)
		}
		doc := elasticsearch.AttachmentDoc{
			DocKind:      elasticsearch.DocKindAttachment,
			AttachmentID: ev.AttachmentID,
			MessageID:    ev.MessageID,
			GroupID:      ev.GroupID,
			ChannelID:    ev.ChannelID,
			Filename:     ev.Filename,
			ContentType:  ev.ContentType,
			CreatedAt:    ev.CreatedAt,
		}
		return &elasticsearch.BulkOp{
			Kind:       elasticsearch.BulkOpIndexAttachment,
			Attachment: &doc,
		}, nil
	case chatEvents.TypeMessageDeleted:
		var ev chatEvents.MessageDeleted
		if err := json.Unmarshal(normalized, &ev); err != nil {
			return nil, fmt.Errorf("%w: %w", errInvalidEventPayload, err)
		}
		if ev.MessageID == "" {
			return nil, fmt.Errorf("%w: missing message id in event", errInvalidEventPayload)
		}
		return &elasticsearch.BulkOp{
			Kind:      elasticsearch.BulkOpDeleteMessage,
			MessageID: ev.MessageID,
		}, nil
	default:
		return nil, nil
	}
}

func buildMessageOp(groupID, channelID string, msg chatEvents.Message) (*elasticsearch.BulkOp, error) {
	if msg.ID == "" {
		return nil, fmt.Errorf("%w: missing message id in event", errInvalidEventPayload)
	}
	doc := elasticsearch.MessageDoc{
		DocKind:           elasticsearch.DocKindMessage,
		MessageID:         msg.ID,
		GroupID:           groupID,
		ChannelID:         channelID,
		AuthorID:          msg.AuthorID,
		AuthorDisplayName: msg.AuthorDisplayName,
		Body:              msg.Body,
		CreatedAt:         msg.CreatedAt,
	}
	return &elasticsearch.BulkOp{
		Kind:    elasticsearch.BulkOpIndexMessage,
		Message: &doc,
	}, nil
}

// InvalidEventPayload reports poison Kafka JSON for delivery to skip commit.
func InvalidEventPayload(err error) bool {
	return errors.Is(err, errInvalidEventPayload)
}

// RetryDelays are backoff steps for transient indexing failures.
func RetryDelays() []time.Duration {
	return []time.Duration{100 * time.Millisecond, 500 * time.Millisecond, 1500 * time.Millisecond}
}
