package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/opentracing/opentracing-go"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	authMock "github.com/AleksK1NG/api-mc/internal/auth/mock"
	"github.com/AleksK1NG/api-mc/internal/middleware"
	"github.com/AleksK1NG/api-mc/internal/models"
	sessMock "github.com/AleksK1NG/api-mc/internal/session/mock"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

const (
	sessionCookieName = "session_id"
	sessionPrefix     = "api-session: "
)

func sessionKey(sessionID string) string {
	return sessionPrefix + sessionID
}

func setupTestConfig() *config.Config {
	return &config.Config{
		Session: config.Session{
			Name:   sessionCookieName,
			Expire: 3600,
		},
		Logger: config.Logger{
			Development: true,
		},
	}
}

type TestSessionScenario struct {
	userID       uuid.UUID
	userEmail    string
	sessionID    string
	sessionKey   string
	sessionModel *models.Session
	userModel    *models.User
}

func newTestSessionScenario() *TestSessionScenario {
	userID := uuid.New()
	sessionID := uuid.New().String()
	sk := sessionKey(sessionID)

	return &TestSessionScenario{
		userID:    userID,
		userEmail: "test@example.com",
		sessionID: sessionID,
		sessionKey: sk,
		sessionModel: &models.Session{
			SessionID: sessionID,
			UserID:    userID,
		},
		userModel: &models.User{
			UserID:    userID,
			Email:     "test@example.com",
			FirstName: "Test",
			LastName:  "User",
		},
	}
}

func TestAuthSessionIntegration_LoginWriteCookie(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	scenario := newTestSessionScenario()

	loginUser := &models.User{
		Email:    scenario.userEmail,
		Password: "password123",
	}

	buf, err := converter.AnyToBytesBuffer(loginUser)
	require.NoError(t, err)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ctx := utils.GetRequestCtx(c)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Login")
	defer span.Finish()

	userWithToken := &models.UserWithToken{
		User:  scenario.userModel,
		Token: "jwt-token",
	}

	mockAuthUC.EXPECT().Login(ctxWithTrace, gomock.Eq(loginUser)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, gomock.Any(), gomock.Eq(3600)).DoAndReturn(
		func(ctx context.Context, sess *models.Session, expire int) (string, error) {
			require.Equal(t, scenario.userID, sess.UserID)
			return scenario.sessionKey, nil
		},
	)

	handlerFunc := authHandlers.Login()
	err = handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	cookies := rec.Result().Cookies()
	var sessCookie *http.Cookie
	for _, ck := range cookies {
		if ck.Name == sessionCookieName {
			sessCookie = ck
			break
		}
	}

	require.NotNil(t, sessCookie, "session cookie should be set")
	require.Equal(t, scenario.sessionKey, sessCookie.Value, "cookie value should be the session key")
	require.Contains(t, sessCookie.Value, sessionPrefix, "cookie value should contain session prefix")

	require.NotEqual(t, scenario.sessionID, sessCookie.Value, "cookie value should NOT be bare session ID")
	require.NotEqual(t, scenario.userID.String(), sessCookie.Value, "cookie value should NOT be user ID")
}

func TestAuthSessionIntegration_RedisSessionKeyQuery(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	scenario := newTestSessionScenario()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(scenario.sessionKey)).DoAndReturn(
		func(ctx context.Context, key string) (*models.Session, error) {
			require.Equal(t, scenario.sessionKey, key, "should query Redis using the full session key")
			require.Contains(t, key, sessionPrefix, "Redis key should have prefix")
			require.NotEqual(t, scenario.sessionID, key, "Redis key should NOT be bare session ID")
			return scenario.sessionModel, nil
		},
	)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(scenario.sessionKey)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(scenario.userID)).Return(scenario.userModel, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true

		sid, ok := c.Get("sid").(string)
		require.True(t, ok)
		require.Equal(t, scenario.sessionID, sid, "context sid should be bare session ID")

		userFromCtx, ok := c.Get("user").(*models.User)
		require.True(t, ok)
		require.Equal(t, scenario.userID, userFromCtx.UserID)

		return c.NoContent(http.StatusOK)
	}

	err := mw.AuthSessionMiddleware(testHandler)(c)
	require.NoError(t, err)
	require.True(t, handlerCalled)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthSessionIntegration_MiddlewareInjectUserContext(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	scenario := newTestSessionScenario()
	scenario.userModel.Password = "sensitive_hash_should_not_be_exposed"

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(scenario.sessionKey)).Return(scenario.sessionModel, nil)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(scenario.sessionKey)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(scenario.userID)).Return(scenario.userModel, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true

		sid, ok := c.Get("sid").(string)
		require.True(t, ok)
		require.Equal(t, scenario.sessionID, sid, "sid should be session ID without prefix")

		uid, ok := c.Get("uid").(uuid.UUID)
		require.True(t, ok)
		require.Equal(t, scenario.userID, uid, "uid should be user UUID")

		userFromCtx, ok := c.Get("user").(*models.User)
		require.True(t, ok)
		require.NotNil(t, userFromCtx)
		require.Equal(t, scenario.userID, userFromCtx.UserID)
		require.Equal(t, "", userFromCtx.Password, "password should be sanitized")

		ctxUser, ok := c.Request().Context().Value(utils.UserCtxKey{}).(*models.User)
		require.True(t, ok)
		require.NotNil(t, ctxUser)
		require.Equal(t, scenario.userID, ctxUser.UserID)

		return c.NoContent(http.StatusOK)
	}

	err := mw.AuthSessionMiddleware(testHandler)(c)
	require.NoError(t, err)
	require.True(t, handlerCalled)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthSessionIntegration_LogoutDeleteSession(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	scenario := newTestSessionScenario()

	e := echo.New()

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	logoutRec := httptest.NewRecorder()
	logoutCtx := e.NewContext(logoutReq, logoutRec)

	ctx := utils.GetRequestCtx(logoutCtx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Logout")
	defer span.Finish()

	mockSessUC.EXPECT().DeleteByID(ctxWithTrace, gomock.Eq(scenario.sessionKey)).DoAndReturn(
		func(ctx context.Context, key string) error {
			require.Equal(t, scenario.sessionKey, key, "should delete using full session key")
			return nil
		},
	)

	logoutHandler := authHandlers.Logout()
	err := logoutHandler(logoutCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, logoutRec.Code)

	deletedCookie := false
	for _, ck := range logoutRec.Result().Cookies() {
		if ck.Name == sessionCookieName && ck.MaxAge < 0 {
			deletedCookie = true
			break
		}
	}
	require.True(t, deletedCookie, "session cookie should be marked for deletion")

	verifyReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	verifyReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	verifyRec := httptest.NewRecorder()
	verifyCtx := e.NewContext(verifyReq, verifyRec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(scenario.sessionKey)).Return(
		nil, fmt.Errorf("session not found"),
	)

	verifyHandler := func(c echo.Context) error {
		t.Fatal("handler should not be called after session deletion")
		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthSessionMiddleware(verifyHandler)(verifyCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, verifyRec.Code, "request after logout should return 401")
}

func TestAuthSessionIntegration_RevokeSession_DeleteOtherSession(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	currentScenario := newTestSessionScenario()

	otherSessionID := uuid.New().String()
	otherSessionKey := sessionKey(otherSessionID)

	e := echo.New()
	revokeReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+otherSessionID, nil)
	revokeReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: currentScenario.sessionKey,
	})
	revokeRec := httptest.NewRecorder()
	revokeCtx := e.NewContext(revokeReq, revokeRec)
	revokeCtx.SetParamNames("session_id")
	revokeCtx.SetParamValues(otherSessionID)

	revokeCtx.Set("user", currentScenario.userModel)
	revokeCtx.Set("sid", currentScenario.sessionID)

	mockSessUC.EXPECT().DeleteSessionByID(gomock.Any(), gomock.Eq(otherSessionKey), gomock.Eq(currentScenario.userID)).DoAndReturn(
		func(ctx context.Context, key string, userID uuid.UUID) error {
			require.Equal(t, otherSessionKey, key, "should revoke using full session key")
			require.Contains(t, key, sessionPrefix, "revoked key should have prefix")
			require.NotEqual(t, otherSessionID, key, "revoked key should NOT be bare session ID")
			require.Equal(t, currentScenario.userID, userID)
			return nil
		},
	)

	revokeHandler := authHandlers.RevokeSession()
	err := revokeHandler(revokeCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, revokeRec.Code)

	verifyReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	verifyReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: otherSessionKey,
	})
	verifyRec := httptest.NewRecorder()
	verifyCtx := e.NewContext(verifyReq, verifyRec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(otherSessionKey)).Return(
		nil, fmt.Errorf("session not found"),
	)

	verifyHandler := func(c echo.Context) error {
		t.Fatal("handler should not be called for revoked session")
		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthSessionMiddleware(verifyHandler)(verifyCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, verifyRec.Code, "revoked session request should return 401")
}

func TestAuthSessionIntegration_RevokeSession_DeleteCurrentSession(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	scenario := newTestSessionScenario()

	e := echo.New()
	revokeReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+scenario.sessionID, nil)
	revokeReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	revokeRec := httptest.NewRecorder()
	revokeCtx := e.NewContext(revokeReq, revokeRec)
	revokeCtx.SetParamNames("session_id")
	revokeCtx.SetParamValues(scenario.sessionID)

	revokeCtx.Set("user", scenario.userModel)
	revokeCtx.Set("sid", scenario.sessionID)

	mockSessUC.EXPECT().DeleteByID(gomock.Any(), gomock.Eq(scenario.sessionKey)).DoAndReturn(
		func(ctx context.Context, key string) error {
			require.Equal(t, scenario.sessionKey, key)
			return nil
		},
	)

	revokeHandler := authHandlers.RevokeSession()
	err := revokeHandler(revokeCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, revokeRec.Code)

	deletedCookie := false
	for _, ck := range revokeRec.Result().Cookies() {
		if ck.Name == sessionCookieName && ck.MaxAge < 0 {
			deletedCookie = true
			break
		}
	}
	require.True(t, deletedCookie, "cookie should be deleted when revoking current session")

	verifyReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	verifyReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: scenario.sessionKey,
	})
	verifyRec := httptest.NewRecorder()
	verifyCtx := e.NewContext(verifyReq, verifyRec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(scenario.sessionKey)).Return(
		nil, fmt.Errorf("session not found"),
	)

	verifyHandler := func(c echo.Context) error {
		t.Fatal("handler should not be called after current session revoked")
		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthSessionMiddleware(verifyHandler)(verifyCtx)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, verifyRec.Code, "current session request after revoke should return 401")
}

func TestAuthSessionIntegration_CookieValueSessionIDRedisKey_NotMixedUp(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	scenario := newTestSessionScenario()

	loginUser := &models.User{
		Email:    scenario.userEmail,
		Password: "password123",
	}

	buf, err := converter.AnyToBytesBuffer(loginUser)
	require.NoError(t, err)

	e := echo.New()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(buf.String()))
	loginReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	loginRec := httptest.NewRecorder()
	loginCtx := e.NewContext(loginReq, loginRec)

	ctx := utils.GetRequestCtx(loginCtx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Login")
	defer span.Finish()

	userWithToken := &models.UserWithToken{
		User:  scenario.userModel,
		Token: "jwt-token",
	}

	mockAuthUC.EXPECT().Login(ctxWithTrace, gomock.Eq(loginUser)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, gomock.Any(), gomock.Eq(3600)).Return(scenario.sessionKey, nil)

	loginHandler := authHandlers.Login()
	err = loginHandler(loginCtx)
	require.NoError(t, err)

	var cookieValue string
	for _, ck := range loginRec.Result().Cookies() {
		if ck.Name == sessionCookieName {
			cookieValue = ck.Value
			break
		}
	}

	require.NotEmpty(t, cookieValue)

	bareSessionID := scenario.sessionID
	fullRedisKey := scenario.sessionKey
	userIDStr := scenario.userID.String()

	require.Equal(t, fullRedisKey, cookieValue, "cookie value should equal Redis key")
	require.NotEqual(t, bareSessionID, cookieValue, "cookie value should not equal bare session ID")
	require.NotEqual(t, userIDStr, cookieValue, "cookie value should not equal user ID")

	require.Contains(t, fullRedisKey, sessionPrefix, "Redis key should have prefix")
	require.NotContains(t, bareSessionID, sessionPrefix, "bare session ID should not have prefix")

	require.Equal(t, bareSessionID, scenario.sessionModel.SessionID, "model session ID should be bare")

	verifyReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	verifyReq.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: cookieValue,
	})
	verifyRec := httptest.NewRecorder()
	verifyCtx := e.NewContext(verifyReq, verifyRec)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(cookieValue)).DoAndReturn(
		func(ctx context.Context, key string) (*models.Session, error) {
			require.Equal(t, fullRedisKey, key, "Redis lookup should use full key from cookie")
			return scenario.sessionModel, nil
		},
	)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(cookieValue)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(scenario.userID)).Return(scenario.userModel, nil)

	handlerCalled := false
	testHandler := func(c echo.Context) error {
		handlerCalled = true
		sid, ok := c.Get("sid").(string)
		require.True(t, ok)
		require.Equal(t, bareSessionID, sid, "context sid should be bare session ID")
		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthSessionMiddleware(testHandler)(verifyCtx)
	require.NoError(t, err)
	require.True(t, handlerCalled)

	require.NotEqual(t, cookieValue, bareSessionID, "full key != bare ID")
	require.NotEqual(t, cookieValue, userIDStr, "full key != user ID")
	require.NotEqual(t, bareSessionID, userIDStr, "session ID != user ID")
}

func TestAuthSessionIntegration_MultipleSessions_NoCrossContamination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := authMock.NewMockUseCase(ctrl)
	mockSessUC := sessMock.NewMockUCSession(ctrl)

	cfg := setupTestConfig()
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	mw := middleware.NewMiddlewareManager(mockSessUC, mockAuthUC, cfg, []string{"*"}, apiLogger)

	user1ID := uuid.New()
	user2ID := uuid.New()
	session1ID := uuid.New().String()
	session2ID := uuid.New().String()
	session1Key := sessionKey(session1ID)
	session2Key := sessionKey(session2ID)

	user1 := &models.User{UserID: user1ID, Email: "user1@example.com"}
	user2 := &models.User{UserID: user2ID, Email: "user2@example.com"}
	sess1 := &models.Session{SessionID: session1ID, UserID: user1ID}
	sess2 := &models.Session{SessionID: session2ID, UserID: user2ID}

	e := echo.New()

	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session1Key})
	rec1 := httptest.NewRecorder()
	ctx1 := e.NewContext(req1, rec1)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(session1Key)).Return(sess1, nil)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(session1Key)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(user1ID)).Return(user1, nil)

	handler1Called := false
	handler1 := func(c echo.Context) error {
		handler1Called = true
		u, ok := c.Get("user").(*models.User)
		require.True(t, ok)
		require.Equal(t, user1ID, u.UserID, "session 1 should get user 1")

		sid, ok := c.Get("sid").(string)
		require.True(t, ok)
		require.Equal(t, session1ID, sid, "session 1 should have session1ID")
		return c.NoContent(http.StatusOK)
	}

	err := mw.AuthSessionMiddleware(handler1)(ctx1)
	require.NoError(t, err)
	require.True(t, handler1Called)
	require.Equal(t, http.StatusOK, rec1.Code)

	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session2Key})
	rec2 := httptest.NewRecorder()
	ctx2 := e.NewContext(req2, rec2)

	mockSessUC.EXPECT().GetSessionByID(gomock.Any(), gomock.Eq(session2Key)).Return(sess2, nil)
	mockSessUC.EXPECT().UpdateLastActiveTime(gomock.Any(), gomock.Eq(session2Key)).Return(nil).AnyTimes()
	mockAuthUC.EXPECT().GetByID(gomock.Any(), gomock.Eq(user2ID)).Return(user2, nil)

	handler2Called := false
	handler2 := func(c echo.Context) error {
		handler2Called = true
		u, ok := c.Get("user").(*models.User)
		require.True(t, ok)
		require.Equal(t, user2ID, u.UserID, "session 2 should get user 2")

		sid, ok := c.Get("sid").(string)
		require.True(t, ok)
		require.Equal(t, session2ID, sid, "session 2 should have session2ID")
		return c.NoContent(http.StatusOK)
	}

	err = mw.AuthSessionMiddleware(handler2)(ctx2)
	require.NoError(t, err)
	require.True(t, handler2Called)
	require.Equal(t, http.StatusOK, rec2.Code)

	require.NotEqual(t, session1Key, session2Key)
	require.NotEqual(t, session1ID, session2ID)
	require.NotEqual(t, user1ID, user2ID)

	var resp1 map[string]interface{}
	json.Unmarshal(rec1.Body.Bytes(), &resp1)
	var resp2 map[string]interface{}
	json.Unmarshal(rec2.Body.Bytes(), &resp2)
}
