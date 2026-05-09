package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"

	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

// Comments Repository
type commentsRepo struct {
	db *sqlx.DB
}

// Comments Repository constructor
func NewCommentsRepository(db *sqlx.DB) comments.Repository {
	return &commentsRepo{db: db}
}

// Create comment
func (r *commentsRepo) Create(ctx context.Context, comment *models.Comment) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.Create")
	defer span.Finish()

	c := &models.Comment{}
	if err := r.db.QueryRowxContext(
		ctx,
		createComment,
		&comment.AuthorID,
		&comment.NewsID,
		&comment.ParentID,
		&comment.Message,
	).StructScan(c); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.Create.StructScan")
	}

	return c, nil
}

// Update comment
func (r *commentsRepo) Update(ctx context.Context, comment *models.Comment) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.Update")
	defer span.Finish()

	comm := &models.Comment{}
	if err := r.db.QueryRowxContext(ctx, updateComment, comment.Message, comment.CommentID).StructScan(comm); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.Update.QueryRowxContext")
	}

	return comm, nil
}

// Delete comment
func (r *commentsRepo) Delete(ctx context.Context, commentID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.Delete")
	defer span.Finish()

	result, err := r.db.ExecContext(ctx, deleteComment, commentID)
	if err != nil {
		return errors.Wrap(err, "commentsRepo.Delete.ExecContext")
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "commentsRepo.Delete.RowsAffected")
	}

	if rowsAffected == 0 {
		return errors.Wrap(sql.ErrNoRows, "commentsRepo.Delete.rowsAffected")
	}

	return nil
}

// GetByID comment
func (r *commentsRepo) GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetByID")
	defer span.Finish()

	comment := &models.CommentBase{}
	if err := r.db.GetContext(ctx, comment, getCommentByID, commentID); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetByID.GetContext")
	}
	return comment, nil
}

// GetCommentWithParentByID get comment with parent info for validation
func (r *commentsRepo) GetCommentWithParentByID(ctx context.Context, commentID uuid.UUID) (*comments.CommentWithParent, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetCommentWithParentByID")
	defer span.Finish()

	comment := &comments.CommentWithParent{}
	if err := r.db.GetContext(ctx, comment, getCommentBaseByID, commentID); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetCommentWithParentByID.GetContext")
	}
	return comment, nil
}

// GetAllByNewsID comments
func (r *commentsRepo) GetAllByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetAllByNewsID")
	defer span.Finish()

	var totalCount int
	if err := r.db.QueryRowContext(ctx, getTotalCountByNewsID, newsID).Scan(&totalCount); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.QueryRowContext")
	}
	if totalCount == 0 {
		return &models.CommentsList{
			TotalCount: totalCount,
			TotalPages: utils.GetTotalPages(totalCount, query.GetSize()),
			Page:       query.GetPage(),
			Size:       query.GetSize(),
			HasMore:    utils.GetHasMore(query.GetPage(), totalCount, query.GetSize()),
			Comments:   make([]*models.CommentBase, 0),
		}, nil
	}

	rows, err := r.db.QueryxContext(ctx, getRootCommentsByNewsID, newsID, query.GetOffset(), query.GetLimit())
	if err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.QueryxContext")
	}
	defer rows.Close()

	rootCommentsList := make([]*models.CommentBase, 0, query.GetSize())
	rootCommentIDs := make([]uuid.UUID, 0, query.GetSize())
	for rows.Next() {
		comment := &models.CommentBase{}
		if err = rows.StructScan(comment); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.StructScan")
		}
		rootCommentsList = append(rootCommentsList, comment)
		rootCommentIDs = append(rootCommentIDs, comment.CommentID)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.rows.Err")
	}

	if len(rootCommentIDs) > 0 {
		replyRows, err := r.db.QueryxContext(ctx, getRepliesByParentIDs, rootCommentIDs)
		if err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.QueryReplyContext")
		}
		defer replyRows.Close()

		repliesMap := make(map[uuid.UUID][]*models.CommentBase)
		for replyRows.Next() {
			reply := &models.CommentBase{}
			if err = replyRows.StructScan(reply); err != nil {
				return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.ReplyStructScan")
			}
			if reply.ParentID != nil {
				repliesMap[*reply.ParentID] = append(repliesMap[*reply.ParentID], reply)
			}
		}

		if err = replyRows.Err(); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllByNewsID.replyRows.Err")
		}

		for _, rootComment := range rootCommentsList {
			if replies, ok := repliesMap[rootComment.CommentID]; ok {
				rootComment.Replies = replies
			}
		}
	}

	return &models.CommentsList{
		TotalCount: totalCount,
		TotalPages: utils.GetTotalPages(totalCount, query.GetSize()),
		Page:       query.GetPage(),
		Size:       query.GetSize(),
		HasMore:    utils.GetHasMore(query.GetPage(), totalCount, query.GetSize()),
		Comments:   rootCommentsList,
	}, nil
}
