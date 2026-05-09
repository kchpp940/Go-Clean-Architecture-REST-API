package repository

import (
	"context"
	"encoding/json"
	"log"
	"testing"

	"github.com/alicebob/miniredis"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/internal/auth"
	"github.com/AleksK1NG/api-mc/internal/models"
)

func SetupRedisWithClient() (auth.RedisRepository, *redis.Client) {
	mr, err := miniredis.Run()
	if err != nil {
		log.Fatal(err)
	}
	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	authRedisRepo := NewAuthRedisRepo(client)
	return authRedisRepo, client
}

func TestAuthRedisRepo_GetByIDCtx(t *testing.T) {
	t.Parallel()

	authRedisRepo, _ := SetupRedisWithClient()

	t.Run("GetByIDCtx", func(t *testing.T) {
		key := uuid.New().String()
		userID := uuid.New()
		u := &models.User{
			UserID:    userID,
			FirstName: "Alex",
			LastName:  "Bryksin",
		}

		err := authRedisRepo.SetUserCtx(context.Background(), key, 10, u)
		require.NoError(t, err)
		require.Nil(t, err)

		user, err := authRedisRepo.GetByIDCtx(context.Background(), key)
		require.NoError(t, err)
		require.NotNil(t, user)
	})

	t.Run("GetByIDCtx_SanitizesPassword", func(t *testing.T) {
		key := uuid.New().String()
		userID := uuid.New()
		u := &models.User{
			UserID:    userID,
			FirstName: "Alex",
			LastName:  "Bryksin",
			Password:  "sensitive_password_hash",
			Email:     "alex@example.com",
		}

		err := authRedisRepo.SetUserCtx(context.Background(), key, 10, u)
		require.NoError(t, err)

		user, err := authRedisRepo.GetByIDCtx(context.Background(), key)
		require.NoError(t, err)
		require.NotNil(t, user)
		require.Equal(t, userID, user.UserID)
		require.Equal(t, "Alex", user.FirstName)
		require.Equal(t, "Bryksin", user.LastName)
		require.Equal(t, "alex@example.com", user.Email)
		require.Equal(t, "", user.Password, "password should be sanitized when reading from cache")
	})
}

func TestAuthRedisRepo_SetUserCtx(t *testing.T) {
	t.Parallel()

	authRedisRepo, client := SetupRedisWithClient()

	t.Run("SetUserCtx", func(t *testing.T) {
		key := uuid.New().String()
		userID := uuid.New()
		u := &models.User{
			UserID:    userID,
			FirstName: "Alex",
			LastName:  "Bryksin",
		}

		err := authRedisRepo.SetUserCtx(context.Background(), key, 10, u)
		require.NoError(t, err)
		require.Nil(t, err)
	})

	t.Run("SetUserCtx_SanitizesPasswordBeforeCache", func(t *testing.T) {
		key := uuid.New().String()
		userID := uuid.New()
		originalPassword := "sensitive_password_hash"
		u := &models.User{
			UserID:    userID,
			FirstName: "Alex",
			LastName:  "Bryksin",
			Password:  originalPassword,
			Email:     "alex@example.com",
		}

		err := authRedisRepo.SetUserCtx(context.Background(), key, 10, u)
		require.NoError(t, err)

		require.Equal(t, originalPassword, u.Password, "SetUserCtx should not modify the original user object")

		userBytes, err := client.Get(context.Background(), key).Bytes()
		require.NoError(t, err)

		userFromCache := &models.User{}
		err = json.Unmarshal(userBytes, userFromCache)
		require.NoError(t, err)

		require.Equal(t, userID, userFromCache.UserID)
		require.Equal(t, "Alex", userFromCache.FirstName)
		require.Equal(t, "Bryksin", userFromCache.LastName)
		require.Equal(t, "alex@example.com", userFromCache.Email)
		require.Equal(t, "", userFromCache.Password, "password should be sanitized before writing to cache")
	})
}

func TestAuthRedisRepo_DeleteUserCtx(t *testing.T) {
	t.Parallel()

	authRedisRepo, _ := SetupRedisWithClient()

	t.Run("DeleteUserCtx", func(t *testing.T) {
		key := uuid.New().String()

		err := authRedisRepo.DeleteUserCtx(context.Background(), key)
		require.NoError(t, err)
		require.Nil(t, err)
	})
}
