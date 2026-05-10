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

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/internal/news"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

// News Repository
type newsRepo struct {
	db *sqlx.DB
}

// News repository constructor
func NewNewsRepository(db *sqlx.DB) news.Repository {
	return &newsRepo{db: db}
}

// Create news
func (r *newsRepo) Create(ctx context.Context, news *models.News) (*models.News, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.Create")
	defer span.Finish()

	var n models.News
	if err := r.db.QueryRowxContext(
		ctx,
		createNews,
		&news.AuthorID,
		&news.Title,
		&news.Content,
		&news.ImageURL,
		&news.Category,
		&news.Status,
	).StructScan(&n); err != nil {
		return nil, errors.Wrap(err, "newsRepo.Create.QueryRowxContext")
	}

	return &n, nil
}

// Update news item
func (r *newsRepo) Update(ctx context.Context, news *models.News) (*models.News, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.Update")
	defer span.Finish()

	var n models.News
	if err := r.db.QueryRowxContext(
		ctx,
		updateNews,
		&news.Title,
		&news.Content,
		&news.ImageURL,
		&news.Category,
		&news.Status,
		&news.NewsID,
	).StructScan(&n); err != nil {
		return nil, errors.Wrap(err, "newsRepo.Update.QueryRowxContext")
	}

	return &n, nil
}

// Get single news by id
func (r *newsRepo) GetNewsByID(ctx context.Context, newsID uuid.UUID) (*models.NewsBase, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.GetNewsByID")
	defer span.Finish()

	n := &models.NewsBase{}
	if err := r.db.GetContext(ctx, n, getNewsByID, newsID); err != nil {
		return nil, errors.Wrap(err, "newsRepo.GetNewsByID.GetContext")
	}

	return n, nil
}

// Delete news by id
func (r *newsRepo) Delete(ctx context.Context, newsID uuid.UUID) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.Delete")
	defer span.Finish()

	result, err := r.db.ExecContext(ctx, deleteNews, newsID)
	if err != nil {
		return errors.Wrap(err, "newsRepo.Delete.ExecContext")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "newsRepo.Delete.RowsAffected")
	}
	if rowsAffected == 0 {
		return errors.Wrap(sql.ErrNoRows, "newsRepo.Delete.rowsAffected")
	}

	return nil
}

// buildWhereClause - 动态构建 WHERE 子句
func (r *newsRepo) buildWhereClause(query *models.NewsQuery) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if query.Category != nil && *query.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, *query.Category)
		argIndex++
	}

	if query.AuthorID != nil {
		conditions = append(conditions, fmt.Sprintf("author_id = $%d", argIndex))
		args = append(args, *query.AuthorID)
		argIndex++
	}

	if query.Keyword != nil && *query.Keyword != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR content ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+*query.Keyword+"%")
		argIndex++
	}

	if query.CreateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *query.CreateFrom)
		argIndex++
	}

	if query.CreateTo != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *query.CreateTo)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " AND " + strings.Join(conditions, " AND ")
	}

	return whereClause, args
}

// Get news with filters and stable sorting
func (r *newsRepo) GetNews(ctx context.Context, query *models.NewsQuery) (*models.NewsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.GetNews")
	defer span.Finish()

	whereClause, args := r.buildWhereClause(query)

	countQuery := baseCountQuery + whereClause
	var totalCount int
	if err := r.db.GetContext(ctx, &totalCount, countQuery, args...); err != nil {
		return nil, errors.Wrap(err, "newsRepo.GetNews.GetContext.totalCount")
	}

	if totalCount == 0 {
		return &models.NewsList{
			TotalCount: totalCount,
			TotalPages: 0,
			Page:       query.Page,
			Size:       query.Size,
			HasMore:    false,
			News:       make([]*models.News, 0),
		}, nil
	}

	offset := (query.Page - 1) * query.Size
	offsetIdx := len(args) + 1
	limitIdx := len(args) + 2
	listQuery := baseListQuery + whereClause + orderByClause + fmt.Sprintf(" OFFSET $%d LIMIT $%d", offsetIdx, limitIdx)
	listArgs := append(args, offset, query.Size)

	var newsList = make([]*models.News, 0, query.Size)
	rows, err := r.db.QueryxContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, errors.Wrap(err, "newsRepo.GetNews.QueryxContext")
	}
	defer rows.Close()

	for rows.Next() {
		n := &models.News{}
		if err = rows.StructScan(n); err != nil {
			return nil, errors.Wrap(err, "newsRepo.GetNews.StructScan")
		}
		newsList = append(newsList, n)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "newsRepo.GetNews.rows.Err")
	}

	totalPages := utils.GetTotalPages(totalCount, query.Size)
	hasMore := utils.GetHasMore(query.Page, totalCount, query.Size)

	return &models.NewsList{
		TotalCount: totalCount,
		TotalPages: totalPages,
		Page:       query.Page,
		Size:       query.Size,
		HasMore:    hasMore,
		News:       newsList,
	}, nil
}

// Find news by title
func (r *newsRepo) SearchByTitle(ctx context.Context, title string, pq *utils.PaginationQuery) (*models.NewsList, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "newsRepo.SearchByTitle")
	defer span.Finish()

	var totalCount int
	if err := r.db.GetContext(ctx, &totalCount, findByTitleCount, title); err != nil {
		return nil, errors.Wrap(err, "newsRepo.SearchByTitle.GetContext")
	}
	if totalCount == 0 {
		return &models.NewsList{
			TotalCount: totalCount,
			TotalPages: utils.GetTotalPages(totalCount, pq.GetSize()),
			Page:       pq.GetPage(),
			Size:       pq.GetSize(),
			HasMore:    utils.GetHasMore(pq.GetPage(), totalCount, pq.GetSize()),
			News:       make([]*models.News, 0),
		}, nil
	}

	var newsList = make([]*models.News, 0, pq.GetSize())
	rows, err := r.db.QueryxContext(ctx, findByTitle, title, pq.GetOffset(), pq.GetLimit())
	if err != nil {
		return nil, errors.Wrap(err, "newsRepo.SearchByTitle.QueryxContext")
	}
	defer rows.Close()

	for rows.Next() {
		n := &models.News{}
		if err = rows.StructScan(n); err != nil {
			return nil, errors.Wrap(err, "newsRepo.SearchByTitle.StructScan")
		}
		newsList = append(newsList, n)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "newsRepo.SearchByTitle.rows.Err")
	}

	return &models.NewsList{
		TotalCount: totalCount,
		TotalPages: utils.GetTotalPages(totalCount, pq.GetSize()),
		Page:       pq.GetPage(),
		Size:       pq.GetSize(),
		HasMore:    utils.GetHasMore(pq.GetPage(), totalCount, pq.GetSize()),
		News:       newsList,
	}, nil
}
