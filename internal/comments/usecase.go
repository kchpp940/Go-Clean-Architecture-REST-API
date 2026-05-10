//go:generate mockgen -source usecase.go -destination mock/usecase_mock.go -package mock
package comments

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

type UseCase interface {
	Create(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Update(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Delete(ctx context.Context, commentID uuid.UUID) error
	GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error)
	UpdateStatus(ctx context.Context, commentID uuid.UUID, status models.CommentStatus) (*models.Comment, error)
	GetPublicCommentsByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	GetCommentsByAuthor(ctx context.Context, authorID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	GetAllCommentsForAdmin(ctx context.Context, query *CommentQuery) (*models.CommentsList, error)
}
