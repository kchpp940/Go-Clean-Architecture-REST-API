package http

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/news/mock"
	"github.com/AleksK1NG/api-mc/pkg/converter"
	"github.com/AleksK1NG/api-mc/pkg/httpErrors"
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

	req := &models.CreateNewsRequest{
		Title:   "TestNewsHandlers_Create title",
		Content: "TestNewsHandlers_Create title content some text content",
	}

	buf, err := converter.AnyToBytesBuffer(req)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/news/create", strings.NewReader(buf.String()))
	httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	httpReq = httpReq.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(httpReq, res)
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Create")
	defer span.Finish()

	mockNews := &models.News{
		AuthorID: userID,
		Title:    "TestNewsHandlers_Create title",
		Content:  "TestNewsHandlers_Create title content asdasdsadsadadsad",
		Status:   models.NewsStatusDraft,
	}

	mockNewsUC.EXPECT().Create(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, r *models.CreateNewsRequest) (*models.News, error) {
			require.Equal(t, req.Title, r.Title)
			require.Equal(t, req.Content, r.Content)
			return mockNews, nil
		},
	)

	err = handlerFunc(ctx)
	require.NoError(t, err)

	var createdNews models.News
	err = json.Unmarshal(res.Body.Bytes(), &createdNews)
	require.NoError(t, err)
	require.Equal(t, models.NewsStatusDraft, createdNews.Status)
}

func TestNewsHandlers_Create_DefaultStatusIsDraft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.Create()

	userID := uuid.New()

	req := &models.CreateNewsRequest{
		Title:   "Test news title with enough characters",
		Content: "Test news content that has more than twenty characters",
	}

	buf, err := converter.AnyToBytesBuffer(req)
	require.NoError(t, err)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/news/create", strings.NewReader(buf.String()))
	httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	httpReq = httpReq.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(httpReq, res)
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Create")
	defer span.Finish()

	mockNews := &models.News{
		AuthorID: userID,
		Title:    req.Title,
		Content:  req.Content,
		Status:   models.NewsStatusDraft,
	}

	mockNewsUC.EXPECT().Create(ctxWithTrace, gomock.Any()).Return(mockNews, nil)

	err = handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.Code)

	var createdNews models.News
	err = json.Unmarshal(res.Body.Bytes(), &createdNews)
	require.NoError(t, err)
	require.Equal(t, models.NewsStatusDraft, createdNews.Status)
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
	newsID := uuid.New()

	req := &models.UpdateNewsRequest{
		Title:   "TestNewsHandlers_Update title",
		Content: "TestNewsHandlers_Update title content asdasdsadsadadsad",
	}

	buf, err := converter.AnyToBytesBuffer(req)
	require.NoError(t, err)
	require.NotNil(t, buf)
	require.Nil(t, err)

	httpReq := httptest.NewRequest(http.MethodPut, "/api/v1/news/"+newsID.String(), strings.NewReader(buf.String()))
	httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	httpReq = httpReq.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(httpReq, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues(newsID.String())
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Update")
	defer span.Finish()

	mockNews := &models.News{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    "TestNewsHandlers_Update title",
		Content:  "TestNewsHandlers_Update title content asdasdsadsadadsad",
		Status:   models.NewsStatusDraft,
	}

	mockNewsUC.EXPECT().Update(ctxWithTrace, newsID, gomock.Any()).DoAndReturn(
		func(ctx context.Context, id uuid.UUID, r *models.UpdateNewsRequest) (*models.News, error) {
			require.Equal(t, newsID, id)
			require.Equal(t, req.Title, r.Title)
			require.Equal(t, req.Content, r.Content)
			return mockNews, nil
		},
	)

	err = handlerFunc(ctx)
	require.NoError(t, err)
}

func TestNewsHandlers_Publish(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.Publish()

	userID := uuid.New()
	newsID := uuid.New()

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/news/"+newsID.String()+"/publish", nil)
	httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()
	u := &models.User{
		UserID: userID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, u)
	httpReq = httpReq.WithContext(ctxWithValue)
	e := echo.New()
	ctx := e.NewContext(httpReq, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues(newsID.String())
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Publish")
	defer span.Finish()

	mockNews := &models.News{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    "Draft news title",
		Content:  "Draft news content",
		Status:   models.NewsStatusPublished,
	}

	mockNewsUC.EXPECT().Publish(ctxWithTrace, newsID).Return(mockNews, nil)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.Code)

	var publishedNews models.News
	err = json.Unmarshal(res.Body.Bytes(), &publishedNews)
	require.NoError(t, err)
	require.Equal(t, models.NewsStatusPublished, publishedNews.Status)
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
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 1, q.Page)
			require.Equal(t, 10, q.Size)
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
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 2, q.Page)
			require.Equal(t, 20, q.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_WithCategoryFilter(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?category=tech", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 50,
		TotalPages: 5,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.Category)
			require.Equal(t, "tech", *q.Category)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_WithAuthorFilter(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	authorID := uuid.New()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?author_id="+authorID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 20,
		TotalPages: 2,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.AuthorID)
			require.Equal(t, authorID, *q.AuthorID)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_WithKeywordFilter(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?keyword=golang", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 30,
		TotalPages: 3,
		Page:       1,
		Size:       10,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.Keyword)
			require.Equal(t, "golang", *q.Keyword)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_WithTimeRangeFilter(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?create_from=2024-01-01T00:00:00Z&create_to=2024-12-31T23:59:59Z", nil)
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
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.CreateFrom)
			require.NotNil(t, q.CreateTo)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_GetNews_WithMultipleFilters(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?category=tech&keyword=golang&page=1&size=20", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 40,
		TotalPages: 2,
		Page:       1,
		Size:       20,
		HasMore:    true,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.Category)
			require.Equal(t, "tech", *q.Category)
			require.NotNil(t, q.Keyword)
			require.Equal(t, "golang", *q.Keyword)
			require.Equal(t, 1, q.Page)
			require.Equal(t, 20, q.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 40, response.TotalCount)
}

func TestNewsHandlers_GetNews_InvalidAuthorID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?author_id=invalid-uuid", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNewsHandlers_GetNews_InvalidTimeFormat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?create_from=invalid-time", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, rec.Code)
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
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 1, q.Page)
			require.Equal(t, 10, q.Size)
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
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 4, q.Page)
			require.Equal(t, 10, q.Size)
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

func TestNewsHandlers_GetByID_DraftNews_NonAuthor_Forbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetByID()

	otherUserID := uuid.New()
	newsID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()

	otherUser := &models.User{
		UserID: otherUserID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, otherUser)
	req = req.WithContext(ctxWithValue)

	e := echo.New()
	ctx := e.NewContext(req, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues(newsID.String())
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.GetByID")
	defer span.Finish()

	testErr := httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.New("not the owner"))

	mockNewsUC.EXPECT().GetNewsByID(ctxWithTrace, newsID).Return(nil, testErr)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.Code)
}

func TestNewsHandlers_GetByID_DraftNews_Author_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetByID()

	authorID := uuid.New()
	newsID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()

	authorUser := &models.User{
		UserID: authorID,
	}
	ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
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
		AuthorID: authorID,
		Title:    "Draft news title",
		Content:  "Draft news content",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	mockNewsUC.EXPECT().GetNewsByID(ctxWithTrace, newsID).Return(mockNews, nil)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.Code)

	var newsBase models.NewsBase
	err = json.Unmarshal(res.Body.Bytes(), &newsBase)
	require.NoError(t, err)
	require.Equal(t, newsID, newsBase.NewsID)
	require.Equal(t, models.NewsStatusDraft, newsBase.Status)
}

func TestNewsHandlers_GetByID_PublishedNews_Unauthenticated_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetByID()

	authorID := uuid.New()
	newsID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/"+newsID.String(), nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	res := httptest.NewRecorder()

	e := echo.New()
	ctx := e.NewContext(req, res)
	ctx.SetParamNames("news_id")
	ctx.SetParamValues(newsID.String())
	ctxWithReqID := utils.GetRequestCtx(ctx)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.GetByID")
	defer span.Finish()

	mockNews := &models.NewsBase{
		NewsID:   newsID,
		AuthorID: authorID,
		Title:    "Published news title",
		Content:  "Published news content",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	mockNewsUC.EXPECT().GetNewsByID(ctxWithTrace, newsID).Return(mockNews, nil)

	err := handlerFunc(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.Code)

	var newsBase models.NewsBase
	err = json.Unmarshal(res.Body.Bytes(), &newsBase)
	require.NoError(t, err)
	require.Equal(t, newsID, newsBase.NewsID)
	require.Equal(t, models.NewsStatusPublished, newsBase.Status)
}

func TestNewsHandlers_GetNews_OnlyPublished(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	publishedNews := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published news",
		Content: "Published content",
		Status:  models.NewsStatusPublished,
	}

	mockNewsList := &models.NewsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		News:       []*models.News{publishedNews},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).Return(mockNewsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Len(t, response.News, 1)
	require.Equal(t, models.NewsStatusPublished, response.News[0].Status)
}

func TestNewsHandlers_SearchByTitle_OnlyPublished(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	publishedNews := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published search result",
		Content: "Published content",
		Status:  models.NewsStatusPublished,
	}

	mockNewsList := &models.NewsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		News:       []*models.News{publishedNews},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsUC.EXPECT().SearchByTitle(gomock.Any(), "test", gomock.Any()).Return(mockNewsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Len(t, response.News, 1)
	require.Equal(t, models.NewsStatusPublished, response.News[0].Status)
}

func TestNewsHandlers_GetNews_AllParamsPassedToUseCase(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	category := "tech"
	authorID := uuid.New()
	keyword := "golang"
	createFrom := "2024-01-01T00:00:00Z"
	createTo := "2024-12-31T23:59:59Z"

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/news?category="+category+
			"&author_id="+authorID.String()+
			"&keyword="+keyword+
			"&create_from="+createFrom+
			"&create_to="+createTo+
			"&page=3&size=20", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 50,
		TotalPages: 3,
		Page:       3,
		Size:       20,
		HasMore:    false,
		News:       []*models.News{},
	}

	fromTime, _ := time.Parse(time.RFC3339, createFrom)
	toTime, _ := time.Parse(time.RFC3339, createTo)

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.NotNil(t, q.Category)
			require.Equal(t, category, *q.Category)

			require.NotNil(t, q.AuthorID)
			require.Equal(t, authorID, *q.AuthorID)

			require.NotNil(t, q.Keyword)
			require.Equal(t, keyword, *q.Keyword)

			require.NotNil(t, q.CreateFrom)
			require.Equal(t, fromTime, *q.CreateFrom)

			require.NotNil(t, q.CreateTo)
			require.Equal(t, toTime, *q.CreateTo)

			require.Equal(t, 3, q.Page)
			require.Equal(t, 20, q.Size)

			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Equal(t, 50, response.TotalCount)
	require.Equal(t, 3, response.TotalPages)
	require.Equal(t, 3, response.Page)
	require.Equal(t, 20, response.Size)
}

func TestNewsHandlers_GetNews_OptionalParamsNotSet(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news?page=2&size=15", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsList := &models.NewsList{
		TotalCount: 30,
		TotalPages: 2,
		Page:       2,
		Size:       15,
		HasMore:    false,
		News:       []*models.News{},
	}

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Nil(t, q.Category)
			require.Nil(t, q.AuthorID)
			require.Nil(t, q.Keyword)
			require.Nil(t, q.CreateFrom)
			require.Nil(t, q.CreateTo)
			require.Equal(t, 2, q.Page)
			require.Equal(t, 15, q.Size)
			return mockNewsList, nil
		},
	)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestNewsHandlers_StatusFlow_CreateDraft_Update_Publish(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	userID := uuid.New()
	newsID := uuid.New()
	user := &models.User{
		UserID: userID,
	}

	createReq := &models.CreateNewsRequest{
		Title:   "Test news title with enough length",
		Content: "Test news content with enough length",
	}

	createdDraft := &models.News{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    createReq.Title,
		Content:  createReq.Content,
		Status:   models.NewsStatusDraft,
	}

	updateReq := &models.UpdateNewsRequest{
		Title:   "Updated title with enough length",
		Content: "Updated content with enough length",
	}

	updatedDraft := &models.News{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    updateReq.Title,
		Content:  updateReq.Content,
		Status:   models.NewsStatusDraft,
	}

	publishedNews := &models.News{
		NewsID:   newsID,
		AuthorID: userID,
		Title:    updateReq.Title,
		Content:  updateReq.Content,
		Status:   models.NewsStatusPublished,
	}

	t.Run("Step1_CreateDraft", func(t *testing.T) {
		handlerFunc := newsHandlers.Create()

		buf, err := converter.AnyToBytesBuffer(createReq)
		require.NoError(t, err)

		httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/news/create", strings.NewReader(buf.String()))
		httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		res := httptest.NewRecorder()
		ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
		httpReq = httpReq.WithContext(ctxWithValue)
		e := echo.New()
		ctx := e.NewContext(httpReq, res)
		ctxWithReqID := utils.GetRequestCtx(ctx)
		span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Create")
		defer span.Finish()

		mockNewsUC.EXPECT().Create(ctxWithTrace, gomock.Any()).DoAndReturn(
			func(ctx context.Context, r *models.CreateNewsRequest) (*models.News, error) {
				require.Equal(t, createReq.Title, r.Title)
				require.Equal(t, createReq.Content, r.Content)
				return createdDraft, nil
			},
		)

		err = handlerFunc(ctx)
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, res.Code)

		var result models.News
		err = json.Unmarshal(res.Body.Bytes(), &result)
		require.NoError(t, err)
		require.Equal(t, models.NewsStatusDraft, result.Status, "Created news should be draft")
		require.Equal(t, newsID, result.NewsID)
	})

	t.Run("Step2_UpdateDraft_StatusRemainsDraft", func(t *testing.T) {
		handlerFunc := newsHandlers.Update()

		buf, err := converter.AnyToBytesBuffer(updateReq)
		require.NoError(t, err)

		httpReq := httptest.NewRequest(http.MethodPut, "/api/v1/news/"+newsID.String(), strings.NewReader(buf.String()))
		httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		res := httptest.NewRecorder()
		ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
		httpReq = httpReq.WithContext(ctxWithValue)
		e := echo.New()
		ctx := e.NewContext(httpReq, res)
		ctx.SetParamNames("news_id")
		ctx.SetParamValues(newsID.String())
		ctxWithReqID := utils.GetRequestCtx(ctx)
		span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Update")
		defer span.Finish()

		mockNewsUC.EXPECT().Update(ctxWithTrace, newsID, gomock.Any()).DoAndReturn(
			func(ctx context.Context, id uuid.UUID, r *models.UpdateNewsRequest) (*models.News, error) {
				require.Equal(t, newsID, id)
				require.Equal(t, updateReq.Title, r.Title)
				require.Equal(t, updateReq.Content, r.Content)
				return updatedDraft, nil
			},
		)

		err = handlerFunc(ctx)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.Code)

		var result models.News
		err = json.Unmarshal(res.Body.Bytes(), &result)
		require.NoError(t, err)
		require.Equal(t, models.NewsStatusDraft, result.Status, "Status should remain draft after update")
		require.Equal(t, updateReq.Title, result.Title)
	})

	t.Run("Step3_PublishNews", func(t *testing.T) {
		handlerFunc := newsHandlers.Publish()

		httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/news/"+newsID.String()+"/publish", nil)
		httpReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		res := httptest.NewRecorder()
		ctxWithValue := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
		httpReq = httpReq.WithContext(ctxWithValue)
		e := echo.New()
		ctx := e.NewContext(httpReq, res)
		ctx.SetParamNames("news_id")
		ctx.SetParamValues(newsID.String())
		ctxWithReqID := utils.GetRequestCtx(ctx)
		span, ctxWithTrace := opentracing.StartSpanFromContext(ctxWithReqID, "newsHandlers.Publish")
		defer span.Finish()

		mockNewsUC.EXPECT().Publish(ctxWithTrace, newsID).Return(publishedNews, nil)

		err := handlerFunc(ctx)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.Code)

		var result models.News
		err = json.Unmarshal(res.Body.Bytes(), &result)
		require.NoError(t, err)
		require.Equal(t, models.NewsStatusPublished, result.Status, "News should be published")
		require.Equal(t, newsID, result.NewsID)
	})
}

func TestNewsHandlers_DraftNews_NotInPublicList(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.GetNews()

	publishedNews := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published news in list",
		Content: "Published content",
		Status:  models.NewsStatusPublished,
	}

	mockNewsList := &models.NewsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		News:       []*models.News{publishedNews},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsUC.EXPECT().GetNews(gomock.Any(), gomock.Any()).Return(mockNewsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Len(t, response.News, 1)
	require.Equal(t, models.NewsStatusPublished, response.News[0].Status, "Only published news should be in list")
}

func TestNewsHandlers_DraftNews_NotInSearchResults(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsUC := mock.NewMockUseCase(ctrl)
	newsHandlers := NewNewsHandlers(nil, mockNewsUC, apiLogger)

	handlerFunc := newsHandlers.SearchByTitle()

	publishedNews := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published search result",
		Content: "Published content",
		Status:  models.NewsStatusPublished,
	}

	mockNewsList := &models.NewsList{
		TotalCount: 1,
		TotalPages: 1,
		Page:       1,
		Size:       10,
		HasMore:    false,
		News:       []*models.News{publishedNews},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/news/search?title=test", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockNewsUC.EXPECT().SearchByTitle(gomock.Any(), "test", gomock.Any()).Return(mockNewsList, nil)

	err := handlerFunc(c)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)

	var response models.NewsList
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	require.Len(t, response.News, 1)
	require.Equal(t, models.NewsStatusPublished, response.News[0].Status, "Only published news should be in search results")
}
