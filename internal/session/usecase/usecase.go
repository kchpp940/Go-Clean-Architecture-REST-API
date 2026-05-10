package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/session"
)

// Session use case
type sessionUC struct {
	sessionRepo session.SessRepository
	cfg         *config.Config
}

// New session use case constructor
func NewSessionUseCase(sessionRepo session.SessRepository, cfg *config.Config) session.UCSession {
	return &sessionUC{sessionRepo: sessionRepo, cfg: cfg}
}

// Create new session
func (u *sessionUC) CreateSession(ctx context.Context, session *models.Session, expire int) (string, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.CreateSession")
	defer span.Finish()

	return u.sessionRepo.CreateSession(ctx, session, expire)
}

// Delete session by id
func (u *sessionUC) DeleteByID(ctx context.Context, sessionID string) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.DeleteByID")
	defer span.Finish()

	return u.sessionRepo.DeleteByID(ctx, sessionID)
}

// get session by id
func (u *sessionUC) GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.GetSessionByID")
	defer span.Finish()

	return u.sessionRepo.GetSessionByID(ctx, sessionID)
}

// GetSessionsByUserID returns all active sessions for a user
func (u *sessionUC) GetSessionsByUserID(ctx context.Context, userID uuid.UUID) (*models.SessionList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.GetSessionsByUserID")
	defer span.Finish()

	sessions, err := u.sessionRepo.GetSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &models.SessionList{
		TotalCount: len(sessions),
		Sessions:   sessions,
	}, nil
}

// DeleteSessionByID deletes a specific session belonging to a user
func (u *sessionUC) DeleteSessionByID(ctx context.Context, sessionID string, userID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.DeleteSessionByID")
	defer span.Finish()

	return u.sessionRepo.DeleteSessionByID(ctx, sessionID, userID)
}

// UpdateLastActiveTime updates the last active time of a session
func (u *sessionUC) UpdateLastActiveTime(ctx context.Context, sessionID string) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.UpdateLastActiveTime")
	defer span.Finish()

	return u.sessionRepo.UpdateLastActiveTime(ctx, sessionID)
}

// DeleteAllSessionsByUserID deletes all sessions for a user
func (u *sessionUC) DeleteAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionUC.DeleteAllSessionsByUserID")
	defer span.Finish()

	return u.sessionRepo.DeleteAllSessionsByUserID(ctx, userID)
}
