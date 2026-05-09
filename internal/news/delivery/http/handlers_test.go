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
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/news/mock"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

func TestNewsHandlers_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.Create()

	userID := uuid.New()

	news := &models.News{
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content some text content",
	}

	buf, err := converter.AnyToBytesBuffer(news)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/news/create", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(req, res)
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Create")
	defer span.Finish()

	mockNews := &models.News{
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content asdasdsadsadadsad",
	}

	mockNewsUC.EXPECT().Create(ctxWithTrace, gomock.Any()).Return(mockNews, nil)

	err = handlerFunc(ctx)
	require.NoError(t, err)
}

func TestNewsHandlers_Update(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.Update()

	userID := uuid.New()

	news := &models.News{
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content asdasdsadsadadsad",
	}

	buf, err := converter.AnyToBytesBuffer(news)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/news/f8a3cc26-fbe1-4713-98be-a2927201356e", strings.NewReader(buf.String()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(req, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues("f8a3cc26-fbe1-4713-98be-a2927201356e")
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Update")
	defer span.Finish()

	mockNews := &models.News{
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content asdasdsadsadadsad",
	}

	mockNewsUC.EXPECT().Update(ctxWithTrace, gomock.Any()).Return(mockNews, nil)

	err = handlerFunc(ctx)
	require.NoError(t, err)
}

func TestNewsHandlers_GetByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetByID()

	userID := uuid.New()
	newsID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/f8a3cc26-fbe1-4713-98be-a2927201356e", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	req = req.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(req, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues(newsID.String())
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.GetByID")
	defer span.Finish()

	mockNews := &models.NewsBase{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content asdasdsadsadadsad",
	}

	mockNewsUC.EXPECT().GetNewsByID(ctxWithTrace, newsID).Return(mockNews, nil)

	err := handlerFunc(ctx)
	require.NoError(t, err)
}

func newTestLogger(t *testing.T) logger.Logger {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Mode: "Development",
		},
		Logger: config.Logger{
			Development: true,
			Level:       "error",
			Encoding:    "console",
		},
	}
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()
	return apiLogger
}

func TestNewsHandlers_GetNews_DefaultPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 100,
		TotalPages: 10,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_ValidPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?page=2&size=20", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 100,
		TotalPages: 5,
		Page:       2,
		Size:       20,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 2, pq.Page)
			require.Equal(t, 20, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_InvalidPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?page=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_GetNews_InvalidSize(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?size=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_GetNews_NonNumericPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?page=abc", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_GetNews_SizeExceedsMaxIsError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?size=200", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_GetNews_DefaultPagination_ResponseBody(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 35,
		TotalPages: 4,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 1, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 4, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 35, response.TotalCount)
}

func TestNewsHandlers_GetNews_LastPage_ResponseBody(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?page=4&size=10", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 35,
		TotalPages: 4,
		Page:       4,
		Size:       10,
		HasMore:    false,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 4, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 4, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 4, response.TotalPages)
	require.False(t, response.HasMore)
	require.Equal(t, 35, response.TotalCount)
}

func TestNewsHandlers_SearchByTitle_DefaultPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 25,
		TotalPages: 3,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().SearchByTitle(gomock.Any(), "test", gomock.Any()).DoAndReturn(
		func(ctx context.Context, title string, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 1, pq.Page)
			require.Equal(t, 10, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 1, response.Page)
	require.Equal(t, 10, response.Size)
	require.Equal(t, 3, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 25, response.TotalCount)
}

func TestNewsHandlers_SearchByTitle_ValidPagination(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test&page=2&size=15", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 50,
		TotalPages: 4,
		Page:       2,
		Size:       15,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().SearchByTitle(gomock.Any(), "test", gomock.Any()).DoAndReturn(
		func(ctx context.Context, title string, pq *utils.PaginationQuery) (*models.NewsList, error) {
			require.Equal(t, 2, pq.Page)
			require.Equal(t, 15, pq.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 2, response.Page)
	require.Equal(t, 15, response.Size)
	require.Equal(t, 4, response.TotalPages)
	require.True(t, response.HasMore)
	require.Equal(t, 50, response.TotalCount)
}

func TestNewsHandlers_SearchByTitle_InvalidPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test&page=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_SearchByTitle_InvalidSize(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test&size=0", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_SearchByTitle_SizeExceedsMax(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test&size=200", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_SearchByTitle_NonNumericPage(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test&page=invalid", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
