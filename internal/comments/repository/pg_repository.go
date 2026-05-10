package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"

	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

type commentsRepo struct {
	db *sqlx.DB
}

func NewCommentsRepository(db *sqlx.DB) comments.Repository {
	return &commentsRepo{db: db}
}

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
		string(comment.Status),
	).StructScan(c); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.Create.StructScan")
	}

	return c, nil
}

func (r *commentsRepo) Update(ctx context.Context, comment *models.Comment) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.Update")
	defer span.Finish()

	comm := &models.Comment{}
	if err := r.db.QueryRowxContext(ctx, updateComment, comment.Message, comment.CommentID).StructScan(comm); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.Update.QueryRowxContext")
	}

	return comm, nil
}

func (r *commentsRepo) UpdateStatus(ctx context.Context, commentID uuid.UUID, status models.CommentStatus) (*models.Comment, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.UpdateStatus")
	defer span.Finish()

	comm := &models.Comment{}
	if err := r.db.QueryRowxContext(ctx, updateCommentStatus, string(status), commentID).StructScan(comm); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.UpdateStatus.QueryRowxContext")
	}

	return comm, nil
}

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

func (r *commentsRepo) GetByID(ctx context.Context, commentID uuid.UUID) (*models.CommentBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetByID")
	defer span.Finish()

	comment := &models.CommentBase{}
	if err := r.db.GetContext(ctx, comment, getCommentByID, commentID); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetByID.GetContext")
	}
	return comment, nil
}

func (r *commentsRepo) GetCommentWithParentByID(ctx context.Context, commentID uuid.UUID) (*comments.CommentWithParent, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetCommentWithParentByID")
	defer span.Finish()

	comment := &comments.CommentWithParent{}
	if err := r.db.GetContext(ctx, comment, getCommentBaseByID, commentID); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetCommentWithParentByID.GetContext")
	}
	return comment, nil
}

func (r *commentsRepo) fetchRootCommentsWithReplies(
	ctx context.Context,
	countQuery string,
	countArgs []interface{},
	rootQuery string,
	rootArgs []interface{},
	replyQuery string,
	replyArgsFunc func(rootIDs []uuid.UUID) []interface{},
	query *utils.PaginationQuery,
) (*models.CommentsList, error) {
	var totalCount int
	if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&totalCount); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.QueryRowContext")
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

	rows, err := r.db.QueryxContext(ctx, rootQuery, rootArgs...)
	if err != nil {
		return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.QueryxContext")
	}
	defer rows.Close()

	rootCommentsList := make([]*models.CommentBase, 0, query.GetSize())
	rootCommentIDs := make([]uuid.UUID, 0, query.GetSize())
	for rows.Next() {
		comment := &models.CommentBase{}
		if err = rows.StructScan(comment); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.StructScan")
		}
		rootCommentsList = append(rootCommentsList, comment)
		rootCommentIDs = append(rootCommentIDs, comment.CommentID)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.rows.Err")
	}

	if len(rootCommentIDs) > 0 {
		replyArgs := replyArgsFunc(rootCommentIDs)
		replyRows, err := r.db.QueryxContext(ctx, replyQuery, replyArgs...)
		if err != nil {
			return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.QueryReplyContext")
		}
		defer replyRows.Close()

		repliesMap := make(map[uuid.UUID][]*models.CommentBase)
		for replyRows.Next() {
			reply := &models.CommentBase{}
			if err = replyRows.StructScan(reply); err != nil {
				return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.ReplyStructScan")
			}
			if reply.ParentID != nil {
				repliesMap[*reply.ParentID] = append(repliesMap[*reply.ParentID], reply)
			}
		}

		if err = replyRows.Err(); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.fetchRootCommentsWithReplies.replyRows.Err")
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

func (r *commentsRepo) GetPublicCommentsByNewsID(ctx context.Context, newsID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetPublicCommentsByNewsID")
	defer span.Finish()

	return r.fetchRootCommentsWithReplies(
		ctx,
		publicCommentsCountByNewsID,
		[]interface{}{newsID},
		publicRootCommentsByNewsID,
		[]interface{}{newsID, query.GetOffset(), query.GetLimit()},
		publicRepliesByParentIDs,
		func(rootIDs []uuid.UUID) []interface{} { return []interface{}{rootIDs} },
		query,
	)
}

func (r *commentsRepo) GetCommentsByAuthor(ctx context.Context, authorID uuid.UUID, query *utils.PaginationQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetCommentsByAuthor")
	defer span.Finish()

	return r.fetchRootCommentsWithReplies(
		ctx,
		commentsByAuthorCount,
		[]interface{}{authorID},
		rootCommentsByAuthor,
		[]interface{}{authorID, query.GetOffset(), query.GetLimit()},
		repliesByAuthorParentIDs,
		func(rootIDs []uuid.UUID) []interface{} { return []interface{}{rootIDs, authorID} },
		query,
	)
}

func (r *commentsRepo) buildAdminWhereClause(query *comments.CommentQuery) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if query.NewsID != nil {
		conditions = append(conditions, fmt.Sprintf("c.news_id = $%d", argIndex))
		args = append(args, *query.NewsID)
		argIndex++
	}

	if query.AuthorID != nil {
		conditions = append(conditions, fmt.Sprintf("c.author_id = $%d", argIndex))
		args = append(args, *query.AuthorID)
		argIndex++
	}

	if query.Status != nil {
		conditions = append(conditions, fmt.Sprintf("c.status = $%d", argIndex))
		args = append(args, string(*query.Status))
		argIndex++
	}

	conditions = append(conditions, "c.parent_id IS NULL")

	whereClause := "WHERE " + strings.Join(conditions, " AND ")
	return whereClause, args
}

func (r *commentsRepo) GetAllCommentsForAdmin(ctx context.Context, query *comments.CommentQuery) (*models.CommentsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "commentsRepo.GetAllCommentsForAdmin")
	defer span.Finish()

	whereClause, args := r.buildAdminWhereClause(query)

	baseCountQuery := `SELECT COUNT(c.comment_id) FROM comments c ` + whereClause
	var totalCount int
	if err := r.db.QueryRowContext(ctx, baseCountQuery, args...).Scan(&totalCount); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.QueryRowContext")
	}

	if totalCount == 0 {
		return &models.CommentsList{
			TotalCount: totalCount,
			TotalPages: 0,
			Page:       query.Page,
			Size:       query.Size,
			HasMore:    false,
			Comments:   make([]*models.CommentBase, 0),
		}, nil
	}

	offset := (query.Page - 1) * query.Size
	offsetIdx := len(args) + 1
	limitIdx := len(args) + 2

	baseListQuery := `SELECT concat(u.first_name, ' ', u.last_name) as author, u.avatar as avatar_url, 
						c.message, c.likes, c.updated_at, c.author_id, c.comment_id, c.parent_id, c.status
					FROM comments c
        			LEFT JOIN users u on c.author_id = u.user_id ` + whereClause +
		` ORDER BY c.updated_at DESC OFFSET $` + fmt.Sprintf("%d", offsetIdx) +
		` LIMIT $` + fmt.Sprintf("%d", limitIdx)

	listArgs := append(args, offset, query.Size)

	rows, err := r.db.QueryxContext(ctx, baseListQuery, listArgs...)
	if err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.QueryxContext")
	}
	defer rows.Close()

	rootCommentsList := make([]*models.CommentBase, 0, query.Size)
	rootCommentIDs := make([]uuid.UUID, 0, query.Size)
	for rows.Next() {
		comment := &models.CommentBase{}
		if err = rows.StructScan(comment); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.StructScan")
		}
		rootCommentsList = append(rootCommentsList, comment)
		rootCommentIDs = append(rootCommentIDs, comment.CommentID)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.rows.Err")
	}

	if len(rootCommentIDs) > 0 {
		replyRows, err := r.db.QueryxContext(ctx, allRepliesByParentIDs, rootCommentIDs)
		if err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.QueryReplyContext")
		}
		defer replyRows.Close()

		repliesMap := make(map[uuid.UUID][]*models.CommentBase)
		for replyRows.Next() {
			reply := &models.CommentBase{}
			if err = replyRows.StructScan(reply); err != nil {
				return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.ReplyStructScan")
			}
			if reply.ParentID != nil {
				repliesMap[*reply.ParentID] = append(repliesMap[*reply.ParentID], reply)
			}
		}

		if err = replyRows.Err(); err != nil {
			return nil, errors.Wrap(err, "commentsRepo.GetAllCommentsForAdmin.replyRows.Err")
		}

		for _, rootComment := range rootCommentsList {
			if replies, ok := repliesMap[rootComment.CommentID]; ok {
				rootComment.Replies = replies
			}
		}
	}

	return &models.CommentsList{
		TotalCount: totalCount,
		TotalPages: utils.GetTotalPages(totalCount, query.Size),
		Page:       query.Page,
		Size:       query.Size,
		HasMore:    utils.GetHasMore(query.Page, totalCount, query.Size),
		Comments:   rootCommentsList,
	}, nil
}
