package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/auth/mock"
	"github.com/AleksK1NG/api-mc/internal/models"
	sessMock "github.com/AleksK1NG/api-mc/internal/session/mock"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

func TestMiddlewareManager_AuthSessionMiddleware_PasswordSanitized(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Name: "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	userUID := uuid.New()
	sessionID := uuid.New().String()
	userWithPassword := &models.User{
		UserID:    userUID,
		Email:     "test@example.com",
		Password:  "sensitive_password_hash_should_not_be_exposed",
		FirstName: "Test",
		LastName:  "User",
	}
	sess := &models.Session{
		SessionID: sessionID,
		UserID:    userUID,
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  cfg.Session.Name,
		Value: sessionID,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(sessionID)).Return(sess, nil)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(sessionID)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(userUID)).Return(userWithPassword, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true

		userFromCtx, ok := c.Get("user").(*models.User)
		require.True(t, ok, "user should be in echo context")
		require.NotNil(t, userFromCtx)

		require.Equal(t, userUID, userFromCtx.UserID)
		require.Equal(t, "test@example.com", userFromCtx.Email)
		require.Equal(t, "Test", userFromCtx.FirstName)
		require.Equal(t, "User", userFromCtx.LastName)
		require.Equal(t, "", userFromCtx.Password, "password should be sanitized in echo context")

		ctxUser, ok := c.Request().Context().Value(utils.UserCtxKey{}).(*models.User)
		require.True(t, ok, "user should be in request context")
		require.NotNil(t, ctxUser)
		require.Equal(t, "", ctxUser.Password, "password should be sanitized in request context")

		return c.NoContent(http.StatusOK)
	}

	err := mw.AuthSessionMiddleware(testHandler)(c)
	require.NoError(t, err)
	require.True(t, handlerCalled, "test handler should be called")
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestMiddlewareManager_AuthSessionMiddleware_UpdateLastActiveTime_FailureDoesNotBlockRequest(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Name: "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	userUID := uuid.New()
	sessionID := uuid.New().String()
	user := &models.User{
		UserID:  userUID,
		Email:   "test@example.com",
	}
	sess := &models.Session{
		SessionID: sessionID,
		UserID:    userUID,
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  cfg.Session.Name,
		Value: sessionID,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	updateErr := fmt.Errorf("redis connection error")
	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(sessionID)).Return(sess, nil)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(sessionID)).Return(updateErr).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(userUID)).Return(user, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true
		return c.NoContent(http.StatusOK)
	}

	err := mw.AuthSessionMiddleware(testHandler)(c)
	require.NoError(t, err)
	require.True(t, handlerCalled, "test handler should be called even if UpdateLastActiveTime fails")
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestMiddlewareManager_AuthJWTMiddleware_PasswordSanitized(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Server: config.ServerConfig{
			JwtSecretKey: "test_secret_key",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	userUID := uuid.New()
	userWithPassword := &models.User{
		UserID:    userUID,
		Email:     "test@example.com",
		Password:  "sensitive_password_hash_should_not_be_exposed",
		FirstName: "Test",
		LastName:  "User",
	}

	token, err := utils.GenerateJWTToken(userWithPassword, cfg)
	require.NoError(t, err)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(userUID)).Return(userWithPassword, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true

		userFromCtx, ok := c.Get("user").(*models.User)
		require.True(t, ok, "user should be in echo context")
		require.NotNil(t, userFromCtx)

		require.Equal(t, userUID, userFromCtx.UserID)
		require.Equal(t, "", userFromCtx.Password, "password should be sanitized in echo context")

		ctxUser, ok := c.Request().Context().Value(utils.UserCtxKey{}).(*models.User)
		require.True(t, ok, "user should be in request context")
		require.NotNil(t, ctxUser)
		require.Equal(t, "", ctxUser.Password, "password should be sanitized in request context")

		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthJWTMiddleware(mockAuthUC, cfg)(testHandler)(c)
	require.NoError(t, err)
	require.True(t, handlerCalled, "test handler should be called")
	require.Equal(t, http.StatusOK, rec.Code)
}
