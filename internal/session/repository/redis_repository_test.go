package repository

import (
	"context"
	"log"
	"testing"

	"github.com/alicebob/miniredis"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/session"
)

func SetupRedis() session.SessRepository {
	mr, err := miniredis.Run()
	if err != nil {
		log.Fatal(err)
	}
	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	sessRepository := NewSessionRepository(client, nil)
	return sessRepository
}

func TestSessionRepo_CreateSession(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("CreateSession", func(t *testing.T) {
		sessUUID := uuid.New()
		sess := &models.Session{
			SessionID: sessUUID.String(),
			UserID:    sessUUID,
		}
		s, err := sessRepository.CreateSession(context.Background(), sess, 10)
		require.NoError(t, err)
		require.NotEqual(t, s, "")
	})
}

func TestSessionRepo_GetSessionByID(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("GetSessionByID", func(t *testing.T) {
		sessUUID := uuid.New()
		sess := &models.Session{
			SessionID: sessUUID.String(),
			UserID:    sessUUID,
		}
		createdSess, err := sessRepository.CreateSession(context.Background(), sess, 10)
		require.NoError(t, err)
		require.NotEqual(t, createdSess, "")

		s, err := sessRepository.GetSessionByID(context.Background(), createdSess)
		require.NoError(t, err)
		require.NotEqual(t, s, "")
	})
}

func TestSessionRepo_DeleteByID(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("DeleteByID", func(t *testing.T) {
		sessUUID := uuid.New()
		err := sessRepository.DeleteByID(context.Background(), sessUUID.String())
		require.NoError(t, err)
	})
}

func TestSessionRepo_GetSessionsByUserID(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("GetSessionsByUserID_MultipleSessions", func(t *testing.T) {
		userUUID := uuid.New()

		sess1 := &models.Session{
			UserID:     userUUID,
			DeviceName: "iPhone 15",
			IPAddress:  "192.168.1.1",
			UserAgent:  "Mozilla/5.0 (iPhone)",
		}
		sess2 := &models.Session{
			UserID:     userUUID,
			DeviceName: "MacBook Pro",
			IPAddress:  "192.168.1.2",
			UserAgent:  "Mozilla/5.0 (Macintosh)",
		}

		createdSess1, err := sessRepository.CreateSession(context.Background(), sess1, 10)
		require.NoError(t, err)
		require.NotEmpty(t, createdSess1)

		createdSess2, err := sessRepository.CreateSession(context.Background(), sess2, 10)
		require.NoError(t, err)
		require.NotEmpty(t, createdSess2)

		sessions, err := sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 2)
	})

	t.Run("GetSessionsByUserID_NoSessions", func(t *testing.T) {
		userUUID := uuid.New()
		sessions, err := sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 0)
	})
}

func TestSessionRepo_DeleteSessionByID(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("DeleteSessionByID_Success", func(t *testing.T) {
		userUUID := uuid.New()
		sess := &models.Session{
			UserID:     userUUID,
			DeviceName: "iPhone 15",
			IPAddress:  "192.168.1.1",
			UserAgent:  "Mozilla/5.0 (iPhone)",
		}

		createdSess, err := sessRepository.CreateSession(context.Background(), sess, 10)
		require.NoError(t, err)
		require.NotEmpty(t, createdSess)

		sessions, err := sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 1)

		err = sessRepository.DeleteSessionByID(context.Background(), createdSess, userUUID)
		require.NoError(t, err)

		sessions, err = sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 0)
	})

	t.Run("DeleteSessionByID_WrongUser", func(t *testing.T) {
		userUUID1 := uuid.New()
		userUUID2 := uuid.New()
		sess := &models.Session{
			UserID: userUUID1,
		}

		createdSess, err := sessRepository.CreateSession(context.Background(), sess, 10)
		require.NoError(t, err)
		require.NotEmpty(t, createdSess)

		err = sessRepository.DeleteSessionByID(context.Background(), createdSess, userUUID2)
		require.Error(t, err)
		require.Contains(t, err.Error(), "session does not belong to user")
	})
}

func TestSessionRepo_UpdateLastActiveTime(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("UpdateLastActiveTime", func(t *testing.T) {
		userUUID := uuid.New()
		sess := &models.Session{
			UserID:     userUUID,
			DeviceName: "iPhone 15",
		}

		createdSess, err := sessRepository.CreateSession(context.Background(), sess, 10)
		require.NoError(t, err)
		require.NotEmpty(t, createdSess)

		retrievedSess, err := sessRepository.GetSessionByID(context.Background(), createdSess)
		require.NoError(t, err)
		firstActiveTime := retrievedSess.LastActiveTime

		err = sessRepository.UpdateLastActiveTime(context.Background(), createdSess)
		require.NoError(t, err)

		updatedSess, err := sessRepository.GetSessionByID(context.Background(), createdSess)
		require.NoError(t, err)
		require.True(t, updatedSess.LastActiveTime.After(firstActiveTime) || updatedSess.LastActiveTime.Equal(firstActiveTime))
	})
}

func TestSessionRepo_DeleteAllSessionsByUserID(t *testing.T) {
	t.Parallel()

	sessRepository := SetupRedis()

	t.Run("DeleteAllSessionsByUserID", func(t *testing.T) {
		userUUID := uuid.New()

		sess1 := &models.Session{
			UserID:     userUUID,
			DeviceName: "iPhone 15",
		}
		sess2 := &models.Session{
			UserID:     userUUID,
			DeviceName: "MacBook Pro",
		}
		sess3 := &models.Session{
			UserID:     userUUID,
			DeviceName: "iPad",
		}

		_, err := sessRepository.CreateSession(context.Background(), sess1, 10)
		require.NoError(t, err)
		_, err = sessRepository.CreateSession(context.Background(), sess2, 10)
		require.NoError(t, err)
		_, err = sessRepository.CreateSession(context.Background(), sess3, 10)
		require.NoError(t, err)

		sessions, err := sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 3)

		err = sessRepository.DeleteAllSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)

		sessions, err = sessRepository.GetSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
		require.Len(t, sessions, 0)
	})

	t.Run("DeleteAllSessionsByUserID_NoSessions", func(t *testing.T) {
		userUUID := uuid.New()
		err := sessRepository.DeleteAllSessionsByUserID(context.Background(), userUUID)
		require.NoError(t, err)
	})
}
