package usecase

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/google/uuid"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/httpErrors"
	"github.com/AleksK1NG/api-mc/pkg/logger"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

// Comments UseCase
type commentsUC struct {
	cfg      *config.Config
	commRepo comments.Repository
	logger   logger.Logger
}

// Comments UseCase constructor
func NewCommentsUseCase(cfg *config.Config, commRepo comments.Repository, logger logger.Logger) comments.UseCase {
	return &commentsUC{cfg: cfg, commRepo: commRepo, logger: logger}
}

// Create comment
func (u *commentsUC) Create(ctx context.Context, comment *models.Comment) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.Create")
	defer span.Finish()

	if err := utils.ValidateIsOwner(ctx, comment.AuthorID.String(), u.logger); err != nil {
		return nil, httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.Wrap(err, "commentsUC.Create.ValidateIsOwner"))
	}

	if comment.ParentID != nil {
		parentComm, err := u.commRepo.GetCommentWithParentByID(ctx, *comment.ParentID)
		if err != nil {
			if errors.Cause(err) == sql.ErrNoRows {
				return nil, httpErrors.NewBadRequestError(errors.Wrap(err, "commentsUC.Create.InvalidParentComment"))
			}
			return nil, err
		}
		if parentComm.NewsID != comment.NewsID {
			return nil, httpErrors.NewBadRequestError(errors.New("parent comment belongs to different news"))
		}
		if parentComm.ParentID != nil {
			return nil, httpErrors.NewBadRequestError(errors.New("cannot reply to a reply, only one level of nesting is allowed"))
		}
	}

	return u.commRepo.Create(ctx, comment)
}

// Update comment
func (u *commentsUC) Update(ctx context.Context, comment *models.Comment) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.Update")
	defer span.Finish()

	comm, err := u.commRepo.GetByID(ctx, comment.CommentID)
	if err != nil {
		return nil, err
	}

	if err = utils.ValidateIsOwner(ctx, comm.AuthorID.String(), u.logger); err != nil {
		return nil, httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.Wrap(err, "commentsUC.Update.ValidateIsOwner"))
	}

	updatedComment, err := u.commRepo.Update(ctx, comment)
	if err != nil {
		return nil, err
	}

	return updatedComment, nil
}

// Delete comment
func (u *commentsUC) Delete(ctx context.Context, commentID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.Delete")
	defer span.Finish()

	comm, err := u.commRepo.GetByID(ctx, commentID)
	if err != nil {
		return err
	}

	if err = utils.ValidateIsOwner(ctx, comm.AuthorID.String(), u.logger); err != nil {
		return httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.Wrap(err, "commentsUC.Delete.ValidateIsOwner"))
	}

	if err = u.commRepo.Delete(ctx, commentID); err != nil {
		return err
	}

	return nil
}

// GetByID comment
func (u *commentsUC) GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetByID")
	defer span.Finish()

	return u.commRepo.GetByID(ctx, commentID)
}

// GetAllByNewsID comments
func (u *commentsUC) GetAllByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetAllByNewsID")
	defer span.Finish()

	return u.commRepo.GetAllByNewsID(ctx, newsID, query)
}

// Approve comment
func (u *commentsUC) Approve(ctx context.Context, commentID uuid.UUID) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.Approve")
	defer span.Finish()

	if !isAdmin(ctx) {
		return nil, httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.New("only admin can approve comments"))
	}

	return u.commRepo.UpdateStatus(ctx, commentID, models.CommentStatusApproved)
}

// Reject comment
func (u *commentsUC) Reject(ctx context.Context, commentID uuid.UUID) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.Reject")
	defer span.Finish()

	if !isAdmin(ctx) {
		return nil, httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.New("only admin can reject comments"))
	}

	return u.commRepo.UpdateStatus(ctx, commentID, models.CommentStatusRejected)
}

// GetByAuthorID get comments by current logged-in user
func (u *commentsUC) GetByAuthorID(ctx context.Context, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetByAuthorID")
	defer span.Finish()

	user, err := utils.GetUserFromCtx(ctx)
	if err != nil {
		return nil, httpErrors.NewRestError(http.StatusUnauthorized, "Unauthorized", errors.Wrap(err, "commentsUC.GetByAuthorID.GetUserFromCtx"))
	}

	return u.commRepo.GetByAuthorID(ctx, user.UserID, query)
}

// isAdmin checks if the current user is an admin
func isAdmin(ctx context.Context) bool {
	user, err := utils.GetUserFromCtx(ctx)
	if err != nil {
		return false
	}

	if user.Role == nil {
		return false
	}

	return *user.Role == "admin"
}
