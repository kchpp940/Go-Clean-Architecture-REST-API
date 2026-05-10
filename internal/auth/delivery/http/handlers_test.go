package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/opentracing/opentracing-go"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/auth/mock"
	"github.com/AleksK1NG/api-mc/internal/models"
	mockSess "github.com/AleksK1NG/api-mc/internal/session/mock"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

type sessionMatcher struct {
	expectedUserID   uuid.UUID
	expectedDevice   string
	expectedIP       string
	expectedUA       string
	allowEmptyDevice bool
}

func (m *sessionMatcher) Matches(x interface{}) bool {
	sess, ok := x.(*models.Session)
	if !ok {
		return false
	}
	if sess.UserID != m.expectedUserID {
		return false
	}
	if !m.allowEmptyDevice && sess.DeviceName != m.expectedDevice {
		return false
	}
	if sess.IPAddress != m.expectedIP {
		return false
	}
	if sess.UserAgent != m.expectedUA {
		return false
	}
	if sess.LastActiveTime.IsZero() {
		return false
	}
	if time.Since(sess.LastActiveTime) > 5*time.Second {
		return false
	}
	return true
}

func (m *sessionMatcher) String() string {
	return fmt.Sprintf("session with user_id=%s, device=%s, ip=%s, ua=%s, last_active_time not zero",
		m.expectedUserID, m.expectedDevice, m.expectedIP, m.expectedUA)
}

func MatchSession(userID uuid.UUID, deviceName, ipAddr, userAgent string) gomock.Matcher {
	return &sessionMatcher{
		expectedUserID: userID,
		expectedDevice: deviceName,
		expectedIP:     ipAddr,
		expectedUA:     userAgent,
	}
}

func MatchSessionAllowEmptyDevice(userID uuid.UUID, ipAddr, userAgent string) gomock.Matcher {
	return &sessionMatcher{
		expectedUserID:   userID,
		expectedIP:       ipAddr,
		expectedUA:       userAgent,
		allowEmptyDevice: true,
	}
}

func TestSessionMatcher(t *testing.T) {
	userID := uuid.New()
	now := time.Now()

	matcher := MatchSession(userID, "iPhone", "192.168.1.1", "Mozilla")

	validSess := &models.Session{
		UserID:         userID,
		DeviceName:     "iPhone",
		IPAddress:      "192.168.1.1",
		UserAgent:      "Mozilla",
		LastActiveTime: now,
	}
	require.True(t, matcher.Matches(validSess))

	invalidSess := &models.Session{
		UserID:         userID,
		DeviceName:     "iPhone",
		IPAddress:      "192.168.1.1",
		UserAgent:      "Mozilla",
		LastActiveTime: time.Time{},
	}
	require.False(t, matcher.Matches(invalidSess))

	wrongType := "not a session"
	require.False(t, matcher.Matches(wrongType))

	require.Contains(t, matcher.String(), "iPhone")

	allowEmptyMatcher := MatchSessionAllowEmptyDevice(userID, "192.168.1.1", "Mozilla")
	emptyDeviceSess := &models.Session{
		UserID:         userID,
		DeviceName:     "",
		IPAddress:      "192.168.1.1",
		UserAgent:      "Mozilla",
		LastActiveTime: now,
	}
	require.True(t, allowEmptyMatcher.Matches(emptyDeviceSess))
	require.True(t, allowEmptyMatcher.Matches(validSess))
}

func TestAuthHandlers_Register(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	gender := "male"
	user := &models.User{
		FirstName: "FirstName",
		LastName:  "LastName",
		Email:     "email@gmail.com",
		Password:  "123456",
		Gender:    &gender,
	}

	buf, err := converter.AnyToBytesBuffer(user)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	deviceName := "iPhone 15"
	userAgent := "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15"

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Device-Name", deviceName)
	req.Header.Set("User-Agent", userAgent)
	rec := httptest.NewRecorder()

	c := e.NewContext(req, rec)
	ctx := utils.GetRequestCtx(c)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Register")
	defer span.Finish()

	handlerFunc := authHandlers.Register()

	userUID := uuid.New()
	userWithToken := &models.UserWithToken{
		User: &models.User{
			UserID: userUID,
		},
	}
	session := "session"

	mockAuthUC.EXPECT().Register(ctxWithTrace, gomock.Eq(user)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, MatchSession(userUID, deviceName, req.RemoteAddr, userAgent), 10).Return(session, nil)

	err = handlerFunc(c)
	require.NoError(t, err)
	require.Nil(t, err)
}

func TestAuthHandlers_Login(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	type Login struct {
		Email    string `json:"email" db:"email" validate:"omitempty,lte=60,email"`
		Password string `json:"password,omitempty" db:"password" validate:"required,gte=6"`
	}

	login := &Login{
		Email:    "email@mail.com",
		Password: "123456",
	}

	user := &models.User{
		Email:    login.Email,
		Password: login.Password,
	}

	buf, err := converter.AnyToBytesBuffer(user)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	deviceName := "MacBook Pro"
	userAgent := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Device-Name", deviceName)
	req.Header.Set("User-Agent", userAgent)
	rec := httptest.NewRecorder()

	c := e.NewContext(req, rec)
	ctx := utils.GetRequestCtx(c)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Login")
	defer span.Finish()

	handlerFunc := authHandlers.Login()

	userUID := uuid.New()
	userWithToken := &models.UserWithToken{
		User: &models.User{
			UserID: userUID,
		},
	}
	session := "session"

	mockAuthUC.EXPECT().Login(ctxWithTrace, gomock.Eq(user)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, MatchSession(userUID, deviceName, req.RemoteAddr, userAgent), 10).Return(session, nil)

	err = handlerFunc(c)
	require.NoError(t, err)
	require.Nil(t, err)
}

func TestAuthHandlers_Logout(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	sessionKey := "session-id"
	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
			Name:   sessionKey,
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	cookieValue := "cookieValue"

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.AddCookie(&http.Cookie{Name: sessionKey, Value: cookieValue})

	rec := httptest.NewRecorder()

	c := e.NewContext(req, rec)
	ctx := utils.GetRequestCtx(c)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "auth.Logout")
	defer span.Finish()

	logout := authHandlers.Logout()

	cookie, err := req.Cookie(sessionKey)
	require.NoError(t, err)
	require.NotNil(t, cookie)
	require.NotEqual(t, cookie.Value, "")
	require.Equal(t, cookie.Value, cookieValue)

	mockSessUC.EXPECT().DeleteByID(ctxWithTrace, gomock.Eq(cookie.Value)).Return(nil)

	err = logout(c)
	require.NoError(t, err)
	require.Nil(t, err)
}

func newAuthTestLogger() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Mode: "Development",
		},
		Session: config.Session{
			Expire: 10,
		},
		Logger: config.Logger{
			Development: true,
			Level:       "error",
			Encoding:    "console",
		},
	}
}

func TestAuthHandlers_GetUsers_DefaultPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsersList := &models.UsersList{
		TotalCount: 100,
		TotalPages: 10,
		Page:       1,
		Size:       10,
		HasMore:    true,
		Users:      []*models.User{},
	}

	mockAuthUC.EXPECT().GetUsers(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.UsersList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockUsersList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthHandlers_GetUsers_ValidPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all?page=3&size=15", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsersList := &models.UsersList{
		TotalCount: 100,
		TotalPages: 7,
		Page:       3,
		Size:       15,
		HasMore:    true,
		Users:      []*models.User{},
	}

	mockAuthUC.EXPECT().GetUsers(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.UsersList, error) {
			require.Equal(t, 3, pq.Page)
			require.Equal(t, 15, pq.Size)
			return mockUsersList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthHandlers_GetUsers_InvalidPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all?page=-1", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_GetUsers_InvalidSize(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all?size=-5", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_GetUsers_NonNumericPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all?page=xyz", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_GetUsers_SizeExceedsMaxIsError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all?size=500", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_GetUsers_DefaultPagination_ResponseBody(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.GetUsers()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/all", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsersList := &models.UsersList{
		TotalCount: 35,
		TotalPages: 4,
		Page:       1,
		Size:       10,
		HasMore:    true,
		Users:      []*models.User{},
	}

	mockAuthUC.EXPECT().GetUsers(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.UsersList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockUsersList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.UsersList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 1, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 4, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 35, response.TotalCount)
}

func TestAuthHandlers_FindByName_DefaultPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsersList := &models.UsersList{
		TotalCount: 15,
		TotalPages: 2,
		Page:       1,
		Size:       10,
		HasMore:    true,
		Users:      []*models.User{},
	}

	mockAuthUC.EXPECT().FindByName(gomock.Any(), "john", gomock.Any()).DoAndReturn(
		func(ctx context.Context, name string, pq *utils.PaginationQuery) (*models.UsersList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockUsersList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.UsersList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 1, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 2, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 15, response.TotalCount)
}

func TestAuthHandlers_FindByName_ValidPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john&page=2&size=5", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsersList := &models.UsersList{
		TotalCount: 15,
		TotalPages: 3,
		Page:       2,
		Size:       5,
		HasMore:    true,
		Users:      []*models.User{},
	}

	mockAuthUC.EXPECT().FindByName(gomock.Any(), "john", gomock.Any()).DoAndReturn(
		func(ctx context.Context, name string, pq *utils.PaginationQuery) (*models.UsersList, error) {
			require.Equal(t, 2, pq.Page)
			require.Equal(t, 5, pq.Size)
			return mockUsersList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.UsersList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 2, response.Page)
	require.Equal(t, 5, response.Size)
	require.Equal(t, 3, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 15, response.TotalCount)
}

func TestAuthHandlers_FindByName_InvalidPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john&page=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_FindByName_InvalidSize(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john&size=-5", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_FindByName_SizeExceedsMax(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john&size=150", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_FindByName_NonNumericPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := newAuthTestLogger()

	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)
	handlerFunc := authHandlers.FindByName()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/find?name=john&page=abc", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAuthHandlers_GetActiveSessions(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
			Name:   "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	userUID := uuid.New()
	user := &models.User{
		UserID: userUID,
		Email:  "test@example.com",
	}

	session1ID := uuid.New().String()
	session2ID := uuid.New().String()

	expectedSessionList := &models.SessionList{
		TotalCount: 2,
		Sessions: []*models.Session{
			{
				SessionID:  session1ID,
				UserID:     userUID,
				DeviceName: "iPhone 15",
				IPAddress:  "192.168.1.1",
				UserAgent:  "Mozilla/5.0 (iPhone)",
			},
			{
				SessionID:  session2ID,
				UserID:     userUID,
				DeviceName: "MacBook Pro",
				IPAddress:  "192.168.1.2",
				UserAgent:  "Mozilla/5.0 (Macintosh)",
			},
		},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/sessions", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	c.Set("user", user)

	mockSessUC.EXPECT().GetSessionsByUserID(gomock.Any(), gomock.Eq(userUID)).Return(expectedSessionList, nil)

	handlerFunc := authHandlers.GetActiveSessions()
	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.SessionList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 2, response.TotalCount)
	require.Len(t, response.Sessions, 2)
	require.Equal(t, "iPhone 15", response.Sessions[0].DeviceName)
	require.Equal(t, "MacBook Pro", response.Sessions[1].DeviceName)
}

func TestAuthHandlers_RevokeSession_RevokeOtherDevice(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
			Name:   "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	userUID := uuid.New()
	user := &models.User{
		UserID: userUID,
		Email:  "test@example.com",
	}

	currentSessionID := uuid.New().String()
	otherSessionID := uuid.New().String()

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+otherSessionID, nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.AddCookie(&http.Cookie{
		Name:  cfg.Session.Name,
		Value: "api-session: " + currentSessionID,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("session_id")
	c.SetParamValues(otherSessionID)

	c.Set("user", user)
	c.Set("sid", currentSessionID)

	expectedSessionKey := "api-session: " + otherSessionID
	mockSessUC.EXPECT().DeleteSessionByID(gomock.Any(), gomock.Eq(expectedSessionKey), gomock.Eq(userUID)).Return(nil)

	handlerFunc := authHandlers.RevokeSession()
	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthHandlers_RevokeSession_RevokeCurrentDevice(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
			Name:   "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	userUID := uuid.New()
	user := &models.User{
		UserID: userUID,
		Email:  "test@example.com",
	}

	currentSessionID := uuid.New().String()
	currentSessionKey := "api-session: " + currentSessionID

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/"+currentSessionID, nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.AddCookie(&http.Cookie{
		Name:  cfg.Session.Name,
		Value: currentSessionKey,
	})
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("session_id")
	c.SetParamValues(currentSessionID)

	c.Set("user", user)
	c.Set("sid", currentSessionID)

	mockSessUC.EXPECT().DeleteByID(gomock.Any(), gomock.Eq(currentSessionKey)).Return(nil)

	handlerFunc := authHandlers.RevokeSession()
	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthHandlers_RevokeAllOtherSessions(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthUC := mock.NewMockUseCase(ctrl)
	mockSessUC := mockSess.NewMockUCSession(ctrl)

	cfg := &config.Config{
		Session: config.Session{
			Expire: 10,
			Name:   "session_id",
		},
		Logger: config.Logger{
			Development: true,
		},
	}

	apiLogger := logger.NewApiLogger(cfg)
	authHandlers := NewAuthHandlers(cfg, mockAuthUC, mockSessUC, apiLogger)

	userUID := uuid.New()
	user := &models.User{
		UserID: userUID,
		Email:  "test@example.com",
	}

	currentSessionID := uuid.New().String()
	otherSessionID1 := uuid.New().String()
	otherSessionID2 := uuid.New().String()

	sessionList := &models.SessionList{
		TotalCount: 3,
		Sessions: []*models.Session{
			{
				SessionID:  currentSessionID,
				UserID:     userUID,
				DeviceName: "Current Device",
			},
			{
				SessionID:  otherSessionID1,
				UserID:     userUID,
				DeviceName: "Other Device 1",
			},
			{
				SessionID:  otherSessionID2,
				UserID:     userUID,
				DeviceName: "Other Device 2",
			},
		},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/sessions/all/others", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	c.Set("user", user)
	c.Set("sid", currentSessionID)

	mockSessUC.EXPECT().GetSessionsByUserID(gomock.Any(), gomock.Eq(userUID)).Return(sessionList, nil)

	expectedSessionKey1 := "api-session: " + otherSessionID1
	expectedSessionKey2 := "api-session: " + otherSessionID2

	mockSessUC.EXPECT().DeleteSessionByID(gomock.Any(), gomock.Eq(expectedSessionKey1), gomock.Eq(userUID)).Return(nil)
	mockSessUC.EXPECT().DeleteSessionByID(gomock.Any(), gomock.Eq(expectedSessionKey2), gomock.Eq(userUID)).Return(nil)

	handlerFunc := authHandlers.RevokeAllOtherSessions()
	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}
