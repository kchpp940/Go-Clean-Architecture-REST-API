package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/session"
)

// Session repository
type sessionRepo struct {
	redisClient *redis.Client
	cfg         *config.Config
}

// Session repository constructor
func NewSessionRepository(redisClient *redis.Client, cfg *config.Config) session.SessRepository {
	return &sessionRepo{redisClient: redisClient, cfg: cfg}
}

// Create session in redis
func (s *sessionRepo) CreateSession(ctx context.Context, sess *models.Session, expire int) (string, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.CreateSession")
	defer span.Finish()

	sess.SessionID = uuid.New().String()
	sess.CreatedAt = time.Now()
	sess.LastActiveTime = time.Now()

	sessionKey := session.NewSessionKey(session.SessionID(sess.SessionID))
	userSessionsKey := session.NewUserSessionsKey(sess.UserID.String())

	sessBytes, err := json.Marshal(&sess)
	if err != nil {
		return "", errors.WithMessage(err, "sessionRepo.CreateSession.json.Marshal")
	}

	pipe := s.redisClient.TxPipeline()
	pipe.Set(ctx, sessionKey.String(), sessBytes, time.Second*time.Duration(expire))
	pipe.SAdd(ctx, userSessionsKey.String(), sessionKey.String())
	pipe.Expire(ctx, userSessionsKey.String(), time.Second*time.Duration(expire))

	if _, err = pipe.Exec(ctx); err != nil {
		return "", errors.Wrap(err, "sessionRepo.CreateSession.pipe.Exec")
	}
	return sessionKey.String(), nil
}

// Get session by id
func (s *sessionRepo) GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.GetSessionByID")
	defer span.Finish()

	sessBytes, err := s.redisClient.Get(ctx, sessionID).Bytes()
	if err != nil {
		return nil, errors.Wrap(err, "sessionRep.GetSessionByID.redisClient.Get")
	}

	sess := &models.Session{}
	if err = json.Unmarshal(sessBytes, &sess); err != nil {
		return nil, errors.Wrap(err, "sessionRepo.GetSessionByID.json.Unmarshal")
	}
	return sess, nil
}

// Delete session by id
func (s *sessionRepo) DeleteByID(ctx context.Context, sessionID string) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.DeleteByID")
	defer span.Finish()

	sess, err := s.GetSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return errors.Wrap(err, "sessionRepo.DeleteByID.GetSessionByID")
	}

	userSessionsKey := session.NewUserSessionsKey(sess.UserID.String())

	pipe := s.redisClient.TxPipeline()
	pipe.Del(ctx, sessionID)
	pipe.SRem(ctx, userSessionsKey.String(), sessionID)

	if _, err = pipe.Exec(ctx); err != nil {
		return errors.Wrap(err, "sessionRepo.DeleteByID.pipe.Exec")
	}
	return nil
}

// GetSessionsByUserID returns all active sessions for a user
func (s *sessionRepo) GetSessionsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Session, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.GetSessionsByUserID")
	defer span.Finish()

	userSessionsKey := session.NewUserSessionsKey(userID.String())

	sessionKeys, err := s.redisClient.SMembers(ctx, userSessionsKey.String()).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return []*models.Session{}, nil
		}
		return nil, errors.Wrap(err, "sessionRepo.GetSessionsByUserID.SMembers")
	}

	sessions := make([]*models.Session, 0, len(sessionKeys))
	for _, sessionKey := range sessionKeys {
		sessBytes, err := s.redisClient.Get(ctx, sessionKey).Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				s.redisClient.SRem(ctx, userSessionsKey.String(), sessionKey)
				continue
			}
			return nil, errors.Wrap(err, "sessionRepo.GetSessionsByUserID.redisClient.Get")
		}

		sess := &models.Session{}
		if err = json.Unmarshal(sessBytes, &sess); err != nil {
			return nil, errors.Wrap(err, "sessionRepo.GetSessionsByUserID.json.Unmarshal")
		}
		sessions = append(sessions, sess)
	}

	return sessions, nil
}

// DeleteSessionByID deletes a specific session belonging to a user
func (s *sessionRepo) DeleteSessionByID(ctx context.Context, sessionID string, userID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.DeleteSessionByID")
	defer span.Finish()

	sess, err := s.GetSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return errors.Wrap(err, "sessionRepo.DeleteSessionByID.GetSessionByID")
	}

	if sess.UserID != userID {
		return errors.New("session does not belong to user")
	}

	return s.DeleteByID(ctx, sessionID)
}

// UpdateLastActiveTime updates the last active time of a session
func (s *sessionRepo) UpdateLastActiveTime(ctx context.Context, sessionID string) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.UpdateLastActiveTime")
	defer span.Finish()

	sess, err := s.GetSessionByID(ctx, sessionID)
	if err != nil {
		return errors.Wrap(err, "sessionRepo.UpdateLastActiveTime.GetSessionByID")
	}

	sess.LastActiveTime = time.Now()

	sessBytes, err := json.Marshal(&sess)
	if err != nil {
		return errors.WithMessage(err, "sessionRepo.UpdateLastActiveTime.json.Marshal")
	}

	ttl := s.redisClient.TTL(ctx, sessionID).Val()
	if ttl > 0 {
		if err = s.redisClient.Set(ctx, sessionID, sessBytes, ttl).Err(); err != nil {
			return errors.Wrap(err, "sessionRepo.UpdateLastActiveTime.redisClient.Set")
		}
	}

	return nil
}

// DeleteAllSessionsByUserID deletes all sessions for a user
func (s *sessionRepo) DeleteAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sessionRepo.DeleteAllSessionsByUserID")
	defer span.Finish()

	userSessionsKey := session.NewUserSessionsKey(userID.String())

	sessionKeys, err := s.redisClient.SMembers(ctx, userSessionsKey.String()).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return errors.Wrap(err, "sessionRepo.DeleteAllSessionsByUserID.SMembers")
	}

	if len(sessionKeys) == 0 {
		return nil
	}

	pipe := s.redisClient.TxPipeline()
	for _, sessionKey := range sessionKeys {
		pipe.Del(ctx, sessionKey)
	}
	pipe.Del(ctx, userSessionsKey.String())

	if _, err = pipe.Exec(ctx); err != nil {
		return errors.Wrap(err, "sessionRepo.DeleteAllSessionsByUserID.pipe.Exec")
	}

	return nil
}
