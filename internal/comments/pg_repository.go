//go:generate mockgen -source pg_repository.go -destination mock/pg_repository_mock.go -package mock
package comments

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

type CommentWithParent struct {
	CommentID uuid.UUID            `db:"comment_id"`
	AuthorID  uuid.UUID            `db:"author_id"`
	ParentID  *uuid.UUID           `db:"parent_id"`
	NewsID    uuid.UUID            `db:"news_id"`
	Status    models.CommentStatus `db:"status"`
}

// Comments repository interface
type Repository interface {
	Create(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Update(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Delete(ctx context.Context, commentID uuid.UUID) error
	GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error)
	GetCommentWithParentByID(ctx context.Context, commentID uuid.UUID) (*CommentWithParent, error)
	GetAllByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	UpdateStatus(ctx context.Context, commentID uuid.UUID, status models.CommentStatus) (*models.Comment, error)
	GetByAuthorID(ctx context.Context, authorID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	GetByIDForAdmin(ctx context.Context, commentID uuid.UUID) (*models.Comment, error)
}
