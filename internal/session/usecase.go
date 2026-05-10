//go:generate mockgen -source usecase.go -destination mock/usecase_mock.go -package mock
package session

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
)

// Session use case
type UCSession interface {
	CreateSession(ctx context.Context, session *models.Session, expire int) (string, error)
	GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error)
	DeleteByID(ctx context.Context, sessionID string) error
	GetSessionsByUserID(ctx context.Context, userID uuid.UUID) (*models.SessionList, error)
	DeleteSessionByID(ctx context.Context, sessionID string, userID uuid.UUID) error
	UpdateLastActiveTime(ctx context.Context, sessionID string) error
	DeleteAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error
}
