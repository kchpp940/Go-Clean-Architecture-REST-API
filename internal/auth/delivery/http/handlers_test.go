package http

import (
	"context"
	"encoding/json"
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
	"github.com/AleksK1NG/api-mc/internal/auth/mock"
	"github.com/AleksK1NG/api-mc/internal/models"
	mockSess "github.com/AleksK1NG/api-mc/internal/session/mock"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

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

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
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
	sess := &models.Session{
		UserID: userUID,
	}
	session := "session"

	mockAuthUC.EXPECT().Register(ctxWithTrace, gomock.Eq(user)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, gomock.Eq(sess), 10).Return(session, nil)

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

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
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
	sess := &models.Session{
		UserID: userUID,
	}
	session := "session"

	mockAuthUC.EXPECT().Login(ctxWithTrace, gomock.Eq(user)).Return(userWithToken, nil)
	mockSessUC.EXPECT().CreateSession(ctxWithTrace, gomock.Eq(sess), 10).Return(session, nil)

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
	sessionKey := "session-id"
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
