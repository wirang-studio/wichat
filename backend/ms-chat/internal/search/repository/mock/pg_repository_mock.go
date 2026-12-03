package mock

import (
	"context"

	"github.com/wichat/wichat/backend/ms-chat/internal/models"
	"github.com/wichat/wichat/backend/ms-chat/internal/search/repository"
)

type pgRepositoryMock struct{}

// NewPgRepositoryMock constructs a stub Postgres search repository for tests.
func NewPgRepositoryMock() repository.PgRepository {
	return pgRepositoryMock{}
}

func (pgRepositoryMock) SearchMessagesFTS(_ context.Context, _, _ string, _ []string, _ int) ([]models.MessageSearchHit, error) {
	return nil, nil
}

func (pgRepositoryMock) ListMessagesForBackfill(_ context.Context, _ string, _ int) ([]repository.BackfillMessage, error) {
	return nil, nil
}
