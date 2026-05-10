package usecase

import (
	"context"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/news/mock"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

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

func TestNewsUC_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, nil, apiLogger)

	userUID := uuid.New()

	req := &models.CreateNewsRequest{
		Title:   "Title long text string greater then 20 characters",
		Content: "Content long text string greater then 20 characters",
	}

	expectedNews := &models.News{
		AuthorID: userUID,
		Title:    "Title long text string greater then 20 characters",
		Content:  "Content long text string greater then 20 characters",
		Status:   models.NewsStatusDraft,
	}

	user := &models.User{
		UserID: userUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Create")
	defer span.Finish()

	mockNewsRepo.EXPECT().Create(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, userUID, n.AuthorID)
			require.Equal(t, req.Title, n.Title)
			require.Equal(t, req.Content, n.Content)
			require.Equal(t, models.NewsStatusDraft, n.Status)
			return expectedNews, nil
		},
	)

	createdNews, err := newsUC.Create(ctx, req)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, createdNews)
}

func TestNewsUC_Create_WithImageAndCategory_Regression(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	userUID := uuid.New()
	newsUID := uuid.New()
	imageURL := "https://example.com/news-image.jpg"
	category := "technology"

	req := &models.CreateNewsRequest{
		Title:    "Test news title with sufficient length",
		Content:  "Test news content that has more than twenty characters",
		ImageURL: &imageURL,
		Category: &category,
	}

	createdNews := &models.News{
		NewsID:   newsUID,
		AuthorID: userUID,
		Title:    "Test news title with sufficient length",
		Content:  "Test news content that has more than twenty characters",
		ImageURL: &imageURL,
		Category: &category,
		Status:   models.NewsStatusDraft,
	}

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: userUID,
		Title:    "Test news title with sufficient length",
		Content:  "Test news content that has more than twenty characters",
		ImageURL: &imageURL,
		Category: &category,
		Status:   models.NewsStatusDraft,
		Author:   "Test User",
	}

	user := &models.User{
		UserID: userUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)

	span, ctxWithTraceCreate := opentracing.StartSpanFromContext(ctx, "newsUC.Create")
	mockNewsRepo.EXPECT().Create(ctxWithTraceCreate, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, userUID, n.AuthorID)
			require.Equal(t, req.Title, n.Title)
			require.Equal(t, req.Content, n.Content)
			require.Equal(t, req.ImageURL, n.ImageURL)
			require.Equal(t, req.Category, n.Category)
			require.Equal(t, models.NewsStatusDraft, n.Status)
			return createdNews, nil
		},
	)

	actualCreatedNews, err := newsUC.Create(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, actualCreatedNews)
	require.Equal(t, req.Title, actualCreatedNews.Title)
	require.Equal(t, req.Content, actualCreatedNews.Content)
	require.Equal(t, req.ImageURL, actualCreatedNews.ImageURL)
	require.Equal(t, req.Category, actualCreatedNews.Category)
	require.Equal(t, models.NewsStatusDraft, actualCreatedNews.Status)
	span.Finish()

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	authorCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span2, ctxWithTraceGet := opentracing.StartSpanFromContext(authorCtx, "newsUC.GetNewsByID")
	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTraceGet, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTraceGet, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(ctxWithTraceGet, cacheKey, cacheDuration, newsBase).Return(nil)

	queriedNews, err := newsUC.GetNewsByID(authorCtx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, queriedNews)
	require.Equal(t, createdNews.Title, queriedNews.Title)
	require.Equal(t, createdNews.Content, queriedNews.Content)
	require.Equal(t, createdNews.ImageURL, queriedNews.ImageURL)
	require.Equal(t, createdNews.Category, queriedNews.Category)
	span2.Finish()
}

func TestNewsUC_Update(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	userUID := uuid.New()
	newsUID := uuid.New()

	req := &models.UpdateNewsRequest{
		Title:   "Title long text string greater then 20 characters",
		Content: "Content long text string greater then 20 characters",
	}

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: userUID,
		Title:    "Title long text string greater then 55555 characters",
		Content:  "Content long text string greater then 20 characters",
	}

	updatedNews := &models.News{
		NewsID:   newsUID,
		AuthorID: userUID,
		Title:    "Title long text string greater then 20 characters",
		Content:  "Content long text string greater then 20 characters",
	}

	user := &models.User{
		UserID: userUID,
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID)

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Update")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockNewsRepo.EXPECT().Update(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, newsUID, n.NewsID)
			require.Equal(t, req.Title, n.Title)
			require.Equal(t, req.Content, n.Content)
			require.Equal(t, models.NewsStatus(""), n.Status)
			return updatedNews, nil
		},
	)
	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	result, err := newsUC.Update(ctx, newsUID, req)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, result)
}

func TestNewsUC_GetNewsByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	newsUID := uuid.New()
	newsBase := &models.NewsBase{
		NewsID: newsUID,
	}
	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNewsByID")
	defer span.Finish()
	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID)

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(ctxWithTrace, cacheKey, cacheDuration, newsBase).Return(nil)

	newsByID, err := newsUC.GetNewsByID(ctx, newsBase.NewsID)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, newsByID)
}

func TestNewsUC_Delete(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	newsUID := uuid.New()
	userUID := uuid.New()
	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: userUID,
	}
	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID)

	user := &models.User{
		UserID: userUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, user)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Delete")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsBase.NewsID)).Return(newsBase, nil)
	mockNewsRepo.EXPECT().Delete(ctxWithTrace, gomock.Eq(newsUID)).Return(nil)
	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	err := newsUC.Delete(ctx, newsBase.NewsID)
	require.NoError(t, err)
	require.Nil(t, err)
}

func TestNewsUC_GetNews(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNews")
	defer span.Finish()

	query := &models.NewsQuery{
		Page: 1,
		Size: 10,
	}

	newsList := &models.NewsList{}

	mockNewsRepo.EXPECT().GetNews(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 1, q.Page)
			require.Equal(t, 10, q.Size)
			return newsList, nil
		},
	)

	news, err := newsUC.GetNews(ctx, query)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, news)
}

func TestNewsUC_GetNews_WithFilters(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	category := "tech"
	keyword := "test"

	query := &models.NewsQuery{
		Category: &category,
		Keyword:  &keyword,
		Page:     2,
		Size:     20,
	}

	newsList := &models.NewsList{
		TotalCount: 100,
		TotalPages: 5,
		Page:       2,
		Size:       20,
		HasMore:    true,
		News:       []*models.News{},
	}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNews")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNews(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 2, q.Page)
			require.Equal(t, 20, q.Size)
			require.NotNil(t, q.Category)
			require.Equal(t, "tech", *q.Category)
			require.NotNil(t, q.Keyword)
			require.Equal(t, "test", *q.Keyword)
			return newsList, nil
		},
	)

	result, err := newsUC.GetNews(ctx, query)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 100, result.TotalCount)
}

func TestNewsUC_GetNews_DefaultValues(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	query := &models.NewsQuery{}

	newsList := &models.NewsList{}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNews")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNews(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 1, q.Page)
			require.Equal(t, 10, q.Size)
			return newsList, nil
		},
	)

	result, err := newsUC.GetNews(ctx, query)
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestNewsUC_GetNews_MaxSizeLimit(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	query := &models.NewsQuery{
		Page: 1,
		Size: 200,
	}

	newsList := &models.NewsList{}

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNews")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNews(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, q *models.NewsQuery) (*models.NewsList, error) {
			require.Equal(t, 100, q.Size)
			return newsList, nil
		},
	)

	result, err := newsUC.GetNews(ctx, query)
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestNewsUC_SearchByTitle(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.SearchByTitle")
	defer span.Finish()
	query := &utils.PaginationQuery{
		Size:    10,
		Page:    1,
		OrderBy: "",
	}

	newsList := &models.NewsList{}
	title := "title"

	mockNewsRepo.EXPECT().SearchByTitle(ctxWithTrace, title, query).Return(newsList, nil)

	news, err := newsUC.SearchByTitle(ctx, title, query)
	require.NoError(t, err)
	require.Nil(t, err)
	require.NotNil(t, news)
}

func TestNewsUC_Publish_DraftNews_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content that is long enough",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	publishedNews := &models.News{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content that is long enough",
		Status:   models.NewsStatusPublished,
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Publish")
	defer span.Finish()

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockNewsRepo.EXPECT().Update(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, newsUID, n.NewsID)
			require.Equal(t, models.NewsStatusPublished, n.Status)
			return publishedNews, nil
		},
	)
	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	result, err := newsUC.Publish(ctx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, models.NewsStatusPublished, result.Status)
}

func TestNewsUC_Publish_AlreadyPublished_Error(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Published news title",
		Content:  "Published news content",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Publish")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)

	result, err := newsUC.Publish(ctx, newsUID)
	require.Error(t, err)
	require.Nil(t, result)
}

func TestNewsUC_Publish_NonAuthor_Forbidden(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	otherUserUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	otherUser := &models.User{
		UserID: otherUserUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, otherUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Publish")
	defer span.Finish()

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)

	result, err := newsUC.Publish(ctx, newsUID)
	require.Error(t, err)
	require.Nil(t, result)
}

func TestNewsUC_GetNewsByID_DraftNews_OnlyAuthorCanAccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content that is long enough",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	authorCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(authorCtx, "newsUC.GetNewsByID")
	defer span.Finish()

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(ctxWithTrace, cacheKey, cacheDuration, newsBase).Return(nil)

	result, err := newsUC.GetNewsByID(authorCtx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, newsUID, result.NewsID)
	require.Equal(t, models.NewsStatusDraft, result.Status)
}

func TestNewsUC_GetNewsByID_DraftNews_NonAuthorCannotAccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	otherUserUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content that is long enough",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	otherUser := &models.User{
		UserID: otherUserUID,
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	otherUserCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, otherUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(otherUserCtx, "newsUC.GetNewsByID")
	defer span.Finish()

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)

	result, err := newsUC.GetNewsByID(otherUserCtx, newsUID)
	require.Error(t, err)
	require.Nil(t, result)
}

func TestNewsUC_GetNewsByID_PublishedNews_AnyoneCanAccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	otherUserUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Published news title",
		Content:  "Published news content that is long enough",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	otherUser := &models.User{
		UserID: otherUserUID,
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	otherUserCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, otherUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(otherUserCtx, "newsUC.GetNewsByID")
	defer span.Finish()

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(ctxWithTrace, cacheKey, cacheDuration, newsBase).Return(nil)

	result, err := newsUC.GetNewsByID(otherUserCtx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, newsUID, result.NewsID)
	require.Equal(t, models.NewsStatusPublished, result.Status)
}

func TestNewsUC_GetNewsByID_PublishedNews_UnauthenticatedUserCanAccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := logger.NewApiLogger(nil)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Published news title",
		Content:  "Published news content that is long enough",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNewsByID")
	defer span.Finish()

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(ctxWithTrace, cacheKey, cacheDuration, newsBase).Return(nil)

	result, err := newsUC.GetNewsByID(ctx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, newsUID, result.NewsID)
	require.Equal(t, models.NewsStatusPublished, result.Status)
}

func TestNewsUC_GetNewsByID_DraftNews_UnauthenticatedUserCannotAccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	newsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news title",
		Content:  "Draft news content that is long enough",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	ctx := context.Background()
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.GetNewsByID")
	defer span.Finish()

	mockRedisRepo.EXPECT().GetNewsByIDCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(newsBase, nil)

	result, err := newsUC.GetNewsByID(ctx, newsUID)
	require.Error(t, err)
	require.Nil(t, result)
}

func TestNewsUC_Publish_ClearsCache_Regression(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	draftNews := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news to be published",
		Content:  "Draft content to be published",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	publishedNews := &models.News{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news to be published",
		Content:  "Draft content to be published",
		Status:   models.NewsStatusPublished,
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Publish")
	defer span.Finish()

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(draftNews, nil)
	mockNewsRepo.EXPECT().Update(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, newsUID, n.NewsID)
			require.Equal(t, models.NewsStatusPublished, n.Status)
			return publishedNews, nil
		},
	)

	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	result, err := newsUC.Publish(ctx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, models.NewsStatusPublished, result.Status)
}

func TestNewsUC_Publish_CacheCleared_PreventsStaleDraft_Regression(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	otherUserUID := uuid.New()
	newsUID := uuid.New()

	draftNews := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news",
		Content:  "Draft content",
		Status:   models.NewsStatusDraft,
		Author:   "Test Author",
	}

	publishedNews := &models.News{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news",
		Content:  "Draft content",
		Status:   models.NewsStatusPublished,
	}

	publishedNewsBase := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Draft news",
		Content:  "Draft content",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	authorUser := &models.User{
		UserID: authorUID,
	}
	otherUser := &models.User{
		UserID: otherUserUID,
	}

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	authorCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span1, publishCtx := opentracing.StartSpanFromContext(authorCtx, "newsUC.Publish")

	mockNewsRepo.EXPECT().GetNewsByID(publishCtx, gomock.Eq(newsUID)).Return(draftNews, nil)
	mockNewsRepo.EXPECT().Update(publishCtx, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, models.NewsStatusPublished, n.Status)
			return publishedNews, nil
		},
	)
	mockRedisRepo.EXPECT().DeleteNewsCtx(publishCtx, gomock.Eq(cacheKey)).Return(nil)

	publishedResult, err := newsUC.Publish(authorCtx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, publishedResult)
	require.Equal(t, models.NewsStatusPublished, publishedResult.Status)
	span1.Finish()

	otherUserCtx := context.WithValue(context.Background(), utils.UserCtxKey{}, otherUser)
	span2, getCtx := opentracing.StartSpanFromContext(otherUserCtx, "newsUC.GetNewsByID")

	mockRedisRepo.EXPECT().GetNewsByIDCtx(getCtx, gomock.Eq(cacheKey)).Return(nil, nil)
	mockNewsRepo.EXPECT().GetNewsByID(getCtx, gomock.Eq(newsUID)).Return(publishedNewsBase, nil)
	mockRedisRepo.EXPECT().SetNewsCtx(getCtx, cacheKey, cacheDuration, publishedNewsBase).Return(nil)

	queriedNews, err := newsUC.GetNewsByID(otherUserCtx, newsUID)
	require.NoError(t, err)
	require.NotNil(t, queriedNews)
	require.Equal(t, models.NewsStatusPublished, queriedNews.Status)
	span2.Finish()
}

func TestNewsUC_Update_ClearsCache_Regression(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	existingNews := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "Old title that is long enough",
		Content:  "Old content that has more than twenty characters",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	updatedNews := &models.News{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "New updated title that is long enough",
		Content:  "New updated content that has more than twenty characters",
		Status:   models.NewsStatusPublished,
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	req := &models.UpdateNewsRequest{
		Title:   "New updated title that is long enough",
		Content: "New updated content that has more than twenty characters",
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Update")
	defer span.Finish()

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(existingNews, nil)
	mockNewsRepo.EXPECT().Update(ctxWithTrace, gomock.Any()).DoAndReturn(
		func(ctx context.Context, n *models.News) (*models.News, error) {
			require.Equal(t, newsUID, n.NewsID)
			require.Equal(t, req.Title, n.Title)
			require.Equal(t, req.Content, n.Content)
			return updatedNews, nil
		},
	)
	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	result, err := newsUC.Update(ctx, newsUID, req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, req.Title, result.Title)
}

func TestNewsUC_Delete_ClearsCache_Regression(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	apiLogger := newTestLogger(t)
	mockNewsRepo := mock.NewMockRepository(ctrl)
	mockRedisRepo := mock.NewMockRedisRepository(ctrl)
	newsUC := NewNewsUseCase(nil, mockNewsRepo, mockRedisRepo, apiLogger)

	authorUID := uuid.New()
	newsUID := uuid.New()

	existingNews := &models.NewsBase{
		NewsID:   newsUID,
		AuthorID: authorUID,
		Title:    "News to delete",
		Content:  "Content to delete",
		Status:   models.NewsStatusPublished,
		Author:   "Test Author",
	}

	authorUser := &models.User{
		UserID: authorUID,
	}

	ctx := context.WithValue(context.Background(), utils.UserCtxKey{}, authorUser)
	span, ctxWithTrace := opentracing.StartSpanFromContext(ctx, "newsUC.Delete")
	defer span.Finish()

	cacheKey := fmt.Sprintf("%s: %s", basePrefix, newsUID.String())

	mockNewsRepo.EXPECT().GetNewsByID(ctxWithTrace, gomock.Eq(newsUID)).Return(existingNews, nil)
	mockNewsRepo.EXPECT().Delete(ctxWithTrace, gomock.Eq(newsUID)).Return(nil)
	mockRedisRepo.EXPECT().DeleteNewsCtx(ctxWithTrace, gomock.Eq(cacheKey)).Return(nil)

	err := newsUC.Delete(ctx, newsUID)
	require.NoError(t, err)
}
