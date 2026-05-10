//go:generate mockgen -source pg_repository.go -destination mock/pg_repository_mock.go -package mock
package comments

import (
	"context"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

type CommentWithParent struct {
	CommentID uuid.UUID  `db:"comment_id"`
	AuthorID  uuid.UUID  `db:"author_id"`
	ParentID  *uuid.UUID `db:"parent_id"`
	NewsID    uuid.UUID  `db:"news_id"`
	Status    models.CommentStatus `db:"status"`
}

type CommentQuery struct {
	NewsID   *uuid.UUID            `json:"news_id,omitempty"`
	AuthorID *uuid.UUID            `json:"author_id,omitempty"`
	Status   *models.CommentStatus `json:"status,omitempty"`
	Page     int                   `json:"page" default:"1"`
	Size     int                   `json:"size" default:"10"`
}

type Repository interface {
	Create(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Update(ctx context.Context, comment *models.Comment) (*models.Comment, error)
	Delete(ctx context.Context, commentID uuid.UUID) error
	GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error)
	GetCommentWithParentByID(ctx context.Context, commentID uuid.UUID) (*CommentWithParent, error)
	UpdateStatus(ctx context.Context, commentID uuid.UUID, status models.CommentStatus) (*models.Comment, error)
	GetPublicCommentsByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	GetCommentsByAuthor(ctx context.Context, authorID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error)
	GetAllCommentsForAdmin(ctx context.Context, query *CommentQuery) (*models.CommentsList, error)
}
