package kafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	searchindexservice "github.com/wichat/wichat/backend/ms-chat/internal/search-index/service"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// SearchIndexer consumes chat-events and indexes via search service.
type SearchIndexer interface {
	Run(ctx context.Context) error
}

type searchIndexer struct {
	consumer wikafka.Consumer
	svc      searchindexservice.Service
	log      logger.Logger
}

// NewSearchIndexer wires Kafka delivery for search indexing.
func NewSearchIndexer(consumer wikafka.Consumer, svc searchindexservice.Service, log logger.Logger) SearchIndexer {
	return searchIndexer{consumer: consumer, svc: svc, log: log}
}

const (
	searchBulkMaxSize = 64
	searchBulkMaxWait = 100 * time.Millisecond
)

func (s searchIndexer) Run(ctx context.Context) error {
	if err := s.svc.EnsureIndex(ctx); err != nil {
		return fmt.Errorf("search index: %w", err)
	}

	s.log.Info("search indexer running")

	for {
		batch, err := s.readBatch(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return nil
			}
			return err
		}
		if len(batch) == 0 {
			continue
		}

		if err := s.handleBatchUntilCommitted(ctx, batch); err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return nil
			}
			s.log.Error("search indexer batch failed", "err", err)
		}

		for _, in := range batch {
			if err := s.consumer.Commit(ctx, in); err != nil {
				s.log.Error("search indexer commit", "err", err)
			}
		}
	}
}

func (s searchIndexer) readBatch(ctx context.Context) ([]wikafka.Incoming, error) {
	first, err := s.consumer.Read(ctx)
	if err != nil {
		return nil, err
	}
	batch := make([]wikafka.Incoming, 1, searchBulkMaxSize)
	batch[0] = first

	batchCtx, cancel := context.WithTimeout(ctx, searchBulkMaxWait)
	defer cancel()

	for len(batch) < searchBulkMaxSize {
		next, err := s.consumer.Read(batchCtx)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			break
		}
		batch = append(batch, next)
	}
	return batch, nil
}

func (s searchIndexer) handleBatchUntilCommitted(ctx context.Context, batch []wikafka.Incoming) error {
	values := make([][]byte, len(batch))
	for i, in := range batch {
		values[i] = in.Value
	}
	backoffs := searchindexservice.RetryDelays()
	const maxWait = 30 * time.Second
	for attempt := 0; ; attempt++ {
		poison, err := s.svc.IndexKafkaBatch(ctx, values)
		for _, idx := range poison {
			s.log.Error("search indexer poison payload", "batch_index", idx)
		}
		if err == nil || searchindexservice.InvalidEventPayload(err) {
			return err
		}
		wait := maxWait
		if attempt < len(backoffs) {
			wait = backoffs[attempt]
		} else if attempt < len(backoffs)+5 {
			wait = min(maxWait, time.Second<<uint(attempt-len(backoffs)))
		}
		s.log.Error("search indexer batch failed; retrying in place", "attempt", attempt+1, "batch_size", len(batch), "wait", wait, "err", err)
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
