//go:generate mockgen -source usecase.go -destination mock/usecase_mock.go -package mock
package news

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

// News use case
type UseCase interface {
	Create(ctx context.Context, req *models.CreateNewsRequest) (*models.News, error)
	Update(ctx context.Context, newsID uuid.UUID, req *models.UpdateNewsRequest) (*models.News, error)
	Publish(ctx context.Context, newsID uuid.UUID) (*models.News, error)
	GetNewsByID(ctx context.Context, newsID uuid.UUID) (*models.NewsBase, error)
	Delete(ctx context.Context, newsID uuid.UUID) error
	GetNews(ctx context.Context, pq *utils.PaginationQuery) (*models.NewsList, error)
	SearchByTitle(ctx context.Context, title string, query *utils.PaginationQuery) (*models.NewsList, error)
}
