//go:generate mockgen -source redis_repository.go -destination mock/redis_repository_mock.go -package mock
package session

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
)

// Session repository
type SessRepository interface {
	CreateSession(ctx context.Context, session *models.Session, expire int) (string, error)
	GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error)
	DeleteByID(ctx context.Context, sessionID string) error
	GetSessionsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Session, error)
	DeleteSessionByID(ctx context.Context, sessionID string, userID uuid.UUID) error
	UpdateLastActiveTime(ctx context.Context, sessionID string) error
	DeleteAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error
}
