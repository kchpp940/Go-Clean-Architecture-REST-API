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

type commentsUC struct {
	cfg      *config.Config
	commRepo comments.Repository
	logger   logger.Logger
}

func NewCommentsUseCase(cfg *config.Config, commRepo comments.Repository, logger logger.Logger) comments.UseCase {
	return &commentsUC{cfg: cfg, commRepo: commRepo, logger: logger}
}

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

func (u *commentsUC) UpdateStatus(ctx context.Context, commentID uuid.UUID, status models.CommentStatus) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.UpdateStatus")
	defer span.Finish()

	if !status.IsValid() {
		return nil, httpErrors.NewBadRequestError(errors.New("invalid comment status"))
	}

	return u.commRepo.UpdateStatus(ctx, commentID, status)
}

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

func (u *commentsUC) GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetByID")
	defer span.Finish()

	return u.commRepo.GetByID(ctx, commentID)
}

func (u *commentsUC) GetPublicCommentsByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetPublicCommentsByNewsID")
	defer span.Finish()

	return u.commRepo.GetPublicCommentsByNewsID(ctx, newsID, query)
}

func (u *commentsUC) GetCommentsByAuthor(ctx context.Context, authorID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetCommentsByAuthor")
	defer span.Finish()

	if err := utils.ValidateIsOwner(ctx, authorID.String(), u.logger); err != nil {
		return nil, httpErrors.NewRestError(http.StatusForbidden, "Forbidden", errors.Wrap(err, "commentsUC.GetCommentsByAuthor.ValidateIsOwner"))
	}

	return u.commRepo.GetCommentsByAuthor(ctx, authorID, query)
}

func (u *commentsUC) GetAllCommentsForAdmin(ctx context.Context, query *comments.CommentQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsUC.GetAllCommentsForAdmin")
	defer span.Finish()

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Size <= 0 {
		query.Size = 10
	}

	return u.commRepo.GetAllCommentsForAdmin(ctx, query)
}
