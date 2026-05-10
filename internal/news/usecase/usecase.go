package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/news"
	bizerrors "github.com/AleksK1NG/api-mc/pkg/errors"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

const (
	basePrefix    = "api-news:"
	cacheDuration = 3600
)

// News UseCase
type newsUC struct {
	cfg       *config.Config
	newsRepo  news.Repository
	redisRepo news.RedisRepository
	logger    logger.Logger
}

// News UseCase constructor
func NewNewsUseCase(cfg *config.Config, newsRepo news.Repository, redisRepo news.RedisRepository, logger logger.Logger) news.UseCase {
	return &newsUC{cfg: cfg, newsRepo: newsRepo, redisRepo: redisRepo, logger: logger}
}

// Create news
func (u *newsUC) Create(ctx context.Context, req *models.CreateNewsRequest) (*models.News, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.Create")
	defer span.Finish()

	user, err := utils.GetUserFromCtx(ctx)
	if err != nil {
		return nil, bizerrors.NewUnauthorized(bizerrors.Unauthorized.Error(), errors.WithMessage(err, "newsUC.Create.GetUserFromCtx"))
	}

	if err = utils.ValidateStruct(ctx, req); err != nil {
		return nil, bizerrors.NewBadRequest(bizerrors.BadRequest.Error(), errors.WithMessage(err, "newsUC.Create.ValidateStruct"))
	}

	news := &models.News{
		AuthorID: user.UserID,
		Title:    req.Title,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		Category: req.Category,
		Status:   models.NewsStatusDraft,
	}

	n, err := u.newsRepo.Create(ctx, news)
	if err != nil {
		return nil, err
	}

	return n, err
}

// Update news item
func (u *newsUC) Update(ctx context.Context, newsID uuid.UUID, req *models.UpdateNewsRequest) (*models.News, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.Update")
	defer span.Finish()

	newsByID, err := u.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	if err = utils.ValidateIsOwner(ctx, newsByID.AuthorID.String(), u.logger); err != nil {
		return nil, bizerrors.NewForbidden(bizerrors.Forbidden.Error(), errors.Wrap(err, "newsUC.Update.ValidateIsOwner"))
	}

	if err = utils.ValidateStruct(ctx, req); err != nil {
		return nil, bizerrors.NewBadRequest(bizerrors.BadRequest.Error(), errors.WithMessage(err, "newsUC.Update.ValidateStruct"))
	}

	news := &models.News{
		NewsID:   newsID,
		Title:    req.Title,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		Category: req.Category,
	}

	updatedNews, err := u.newsRepo.Update(ctx, news)
	if err != nil {
		return nil, err
	}

	if err = u.redisRepo.DeleteNewsCtx(ctx, u.getKeyWithPrefix(newsID.String())); err != nil {
		u.logger.Errorf("newsUC.Update.DeleteNewsCtx: %v", err)
	}

	return updatedNews, nil
}

// Publish news - change status from draft to published
func (u *newsUC) Publish(ctx context.Context, newsID uuid.UUID) (*models.News, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.Publish")
	defer span.Finish()

	newsByID, err := u.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	if err = utils.ValidateIsOwner(ctx, newsByID.AuthorID.String(), u.logger); err != nil {
		return nil, bizerrors.NewForbidden(bizerrors.Forbidden.Error(), errors.Wrap(err, "newsUC.Publish.ValidateIsOwner"))
	}

	if newsByID.Status == models.NewsStatusPublished {
		return nil, bizerrors.NewBadRequest("news is already published")
	}

	news := &models.News{
		NewsID: newsID,
		Status: models.NewsStatusPublished,
	}

	updatedNews, err := u.newsRepo.Update(ctx, news)
	if err != nil {
		return nil, err
	}

	if err = u.redisRepo.DeleteNewsCtx(ctx, u.getKeyWithPrefix(newsID.String())); err != nil {
		u.logger.Errorf("newsUC.Publish.DeleteNewsCtx: %v", err)
	}

	return updatedNews, nil
}

// Get news by id
func (u *newsUC) GetNewsByID(ctx context.Context, newsID uuid.UUID) (*models.NewsBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.GetNewsByID")
	defer span.Finish()

	cacheKey := u.getKeyWithPrefix(newsID.String())

	newsBase, err := u.redisRepo.GetNewsByIDCtx(ctx, cacheKey)
	if err != nil {
		u.logger.Errorf("newsUC.GetNewsByID.GetNewsByIDCtx: %v", err)
	}
	if newsBase != nil {
		if newsBase.Status == models.NewsStatusDraft {
			if err = utils.ValidateIsOwner(ctx, newsBase.AuthorID.String(), u.logger); err != nil {
				return nil, bizerrors.NewForbidden(bizerrors.Forbidden.Error(), errors.Wrap(err, "newsUC.GetNewsByID.ValidateIsOwner"))
			}
		}
		return newsBase, nil
	}

	n, err := u.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	if n.Status == models.NewsStatusDraft {
		if err = utils.ValidateIsOwner(ctx, n.AuthorID.String(), u.logger); err != nil {
			return nil, bizerrors.NewForbidden(bizerrors.Forbidden.Error(), errors.Wrap(err, "newsUC.GetNewsByID.ValidateIsOwner"))
		}
	}

	if err = u.redisRepo.SetNewsCtx(ctx, cacheKey, cacheDuration, n); err != nil {
		u.logger.Errorf("newsUC.GetNewsByID.SetNewsCtx: %s", err)
	}

	return n, nil
}

// Delete news
func (u *newsUC) Delete(ctx context.Context, newsID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.Delete")
	defer span.Finish()

	newsByID, err := u.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return err
	}

	if err = utils.ValidateIsOwner(ctx, newsByID.AuthorID.String(), u.logger); err != nil {
		return bizerrors.NewForbidden(bizerrors.Forbidden.Error(), errors.Wrap(err, "newsUC.Delete.ValidateIsOwner"))
	}

	if err = u.newsRepo.Delete(ctx, newsID); err != nil {
		return err
	}

	if err = u.redisRepo.DeleteNewsCtx(ctx, u.getKeyWithPrefix(newsID.String())); err != nil {
		u.logger.Errorf("newsUC.Delete.DeleteNewsCtx: %v", err)
	}

	return nil
}

// Get news with filters
func (u *newsUC) GetNews(ctx context.Context, query *models.NewsQuery) (*models.NewsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.GetNews")
	defer span.Finish()

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Size <= 0 {
		query.Size = 10
	}
	if query.Size > 100 {
		query.Size = 100
	}

	return u.newsRepo.GetNews(ctx, query)
}

// Find nes by title
func (u *newsUC) SearchByTitle(ctx context.Context, title string, query *utils.PaginationQuery) (*models.NewsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsUC.SearchByTitle")
	defer span.Finish()

	return u.newsRepo.SearchByTitle(ctx, title, query)
}

func (u *newsUC) getKeyWithPrefix(newsID string) string {
	return fmt.Sprintf("%s: %s", basePrefix, newsID)
}
