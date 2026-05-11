package repository

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/AleksK1NG/api-mc/pkg/utils"
)

func splitByTopLevelCommas(s string) []string {
	var result []string
	var current strings.Builder
	parenDepth := 0

	for _, r := range s {
		switch r {
		case '(':
			parenDepth++
			current.WriteRune(r)
		case ')':
			parenDepth--
			current.WriteRune(r)
		case ',':
			if parenDepth == 0 {
				result = append(result, strings.TrimSpace(current.String()))
				current.Reset()
			} else {
				current.WriteRune(r)
			}
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		result = append(result, strings.TrimSpace(current.String()))
	}

	return result
}

func TestCreateNewsSQL_PlaceholderRegression(t *testing.T) {
	t.Parallel()

	require.Contains(t, createNews, "image_url", "SQL should contain image_url column")
	require.Contains(t, createNews, "category", "SQL should contain category column")
	require.Contains(t, createNews, "status", "SQL should contain status column")

	columnListPattern := regexp.MustCompile(`INSERT INTO news \(([^)]+)\)`)
	columnMatch := columnListPattern.FindStringSubmatch(createNews)
	require.Len(t, columnMatch, 2, "Should find column list in INSERT statement: %s", createNews)
	columnList := columnMatch[1]

	columns := splitByTopLevelCommas(columnList)
	imageURLColIndex := -1
	categoryColIndex := -1
	statusColIndex := -1
	for i, col := range columns {
		col = strings.TrimSpace(col)
		if col == "image_url" {
			imageURLColIndex = i
		}
		if col == "category" {
			categoryColIndex = i
		}
		if col == "status" {
			statusColIndex = i
		}
	}

	require.NotEqual(t, -1, imageURLColIndex, "image_url should be in column list, columns: %v", columns)
	require.NotEqual(t, -1, categoryColIndex, "category should be in column list, columns: %v", columns)
	require.NotEqual(t, -1, statusColIndex, "status should be in column list, columns: %v", columns)
	require.Less(t, imageURLColIndex, categoryColIndex,
		"image_url (index %d) should appear before category (index %d) in column list",
		imageURLColIndex, categoryColIndex)
	require.Less(t, categoryColIndex, statusColIndex,
		"category (index %d) should appear before status (index %d) in column list",
		categoryColIndex, statusColIndex)

	valuesPattern := regexp.MustCompile(`VALUES \((.+?)\)\s*(?:RETURNING|$)`)
	valuesMatch := valuesPattern.FindStringSubmatch(createNews)
	require.Len(t, valuesMatch, 2, "Should find VALUES clause in: %s", createNews)
	valuesList := valuesMatch[1]

	valuePlaceholders := splitByTopLevelCommas(valuesList)
	require.GreaterOrEqual(t, len(valuePlaceholders), 6,
		"VALUES should have at least 6 placeholders, got: %v", valuePlaceholders)

	imageURLValueIndex := imageURLColIndex
	categoryValueIndex := categoryColIndex
	statusValueIndex := statusColIndex

	require.Less(t, imageURLValueIndex, len(valuePlaceholders),
		"image_url index %d should be within VALUES range %d", imageURLValueIndex, len(valuePlaceholders))
	require.Less(t, categoryValueIndex, len(valuePlaceholders),
		"category index %d should be within VALUES range %d", categoryValueIndex, len(valuePlaceholders))
	require.Less(t, statusValueIndex, len(valuePlaceholders),
		"status index %d should be within VALUES range %d", statusValueIndex, len(valuePlaceholders))

	imageURLValue := valuePlaceholders[imageURLValueIndex]
	categoryValue := valuePlaceholders[categoryValueIndex]
	statusValue := valuePlaceholders[statusValueIndex]

	require.Contains(t, imageURLValue, "$4",
		"image_url (column index %d) should map to placeholder $4, got: %s",
		imageURLValueIndex, imageURLValue)
	require.Contains(t, categoryValue, "$5",
		"category (column index %d) should map to placeholder $5, got: %s",
		categoryValueIndex, categoryValue)
	require.Contains(t, statusValue, "$6",
		"status (column index %d) should map to placeholder $6, got: %s",
		statusValueIndex, statusValue)

	require.NotEqual(t, imageURLValue, categoryValue,
		"image_url and category should use different placeholder expressions")
	require.NotEqual(t, categoryValue, statusValue,
		"category and status should use different placeholder expressions")

	placeholder4Count := strings.Count(createNews, "$4")
	placeholder5Count := strings.Count(createNews, "$5")
	placeholder6Count := strings.Count(createNews, "$6")
	require.Equal(t, 1, placeholder4Count, "$4 should appear exactly once, not shared. SQL: %s", createNews)
	require.Equal(t, 1, placeholder5Count, "$5 should appear exactly once, not shared. SQL: %s", createNews)
	require.Equal(t, 1, placeholder6Count, "$6 should appear exactly once, not shared. SQL: %s", createNews)
}

func TestNewsRepo_Create(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	t.Run("Create", func(t *testing.T) {
		authorUID := uuid.New()
		title := "title"
		content := "content"
		imageURL := "https://example.com/image.jpg"
		category := "tech"
		status := models.NewsStatusDraft

		newsUID := uuid.New()
		rows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status"}).
			AddRow(newsUID, authorUID, title, content, imageURL, category, status)

		news := &models.News{
			AuthorID: authorUID,
			Title:    title,
			Content:  content,
			ImageURL: &imageURL,
			Category: &category,
			Status:   status,
		}

		mock.ExpectQuery(createNews).
			WithArgs(news.AuthorID, news.Title, news.Content, news.ImageURL, news.Category, news.Status).
			WillReturnRows(rows)

		createdNews, err := newsRepo.Create(context.Background(), news)

		require.NoError(t, err)
		require.NotNil(t, createdNews)
		require.Equal(t, news.Title, createdNews.Title)
		require.Equal(t, news.Content, createdNews.Content)
		require.NotNil(t, createdNews.ImageURL)
		require.Equal(t, imageURL, *createdNews.ImageURL)
		require.NotNil(t, createdNews.Category)
		require.Equal(t, category, *createdNews.Category)
		require.Equal(t, status, createdNews.Status)
	})

	t.Run("Create_WithWrongParameterOrder_Regression", func(t *testing.T) {
		authorUID := uuid.New()
		title := "Test news title"
		content := "Test news content"
		imageURL := "https://example.com/correct-image.jpg"
		category := "correct-category"
		status := models.NewsStatusPublished

		newsUID := uuid.New()
		rows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status"}).
			AddRow(newsUID, authorUID, title, content, imageURL, category, status)

		news := &models.News{
			AuthorID: authorUID,
			Title:    title,
			Content:  content,
			ImageURL: &imageURL,
			Category: &category,
			Status:   status,
		}

		mock.ExpectQuery(createNews).
			WithArgs(
				news.AuthorID,
				news.Title,
				news.Content,
				news.ImageURL,
				news.Category,
				news.Status,
			).
			WillReturnRows(rows)

		createdNews, err := newsRepo.Create(context.Background(), news)

		require.NoError(t, err)
		require.NotNil(t, createdNews)
		require.Equal(t, news.AuthorID, createdNews.AuthorID)
		require.Equal(t, news.Title, createdNews.Title)
		require.Equal(t, news.Content, createdNews.Content)

		require.NotNil(t, createdNews.ImageURL, "ImageURL should not be nil")
		require.NotNil(t, createdNews.Category, "Category should not be nil")

		require.Equal(t, imageURL, *createdNews.ImageURL,
			"ImageURL should match original, not be overwritten by Category")
		require.Equal(t, category, *createdNews.Category,
			"Category should match original, not be overwritten by ImageURL")
		require.Equal(t, status, createdNews.Status,
			"Status should match original")

		require.NotEqual(t, *createdNews.ImageURL, *createdNews.Category,
			"ImageURL and Category should have different values, not the same parameter written twice")
	})
}

func TestNewsRepo_Update(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	t.Run("Update", func(t *testing.T) {
		newsUID := uuid.New()
		title := "title"
		content := "content"
		status := models.NewsStatusPublished

		rows := sqlmock.NewRows([]string{"news_id", "title", "content", "status"}).AddRow(newsUID, title, content, status)

		news := &models.News{
			NewsID:  newsUID,
			Title:   title,
			Content: content,
			Status:  status,
		}

		mock.ExpectQuery(updateNews).WithArgs(news.Title,
			news.Content,
			news.ImageURL,
			news.Category,
			news.Status,
			news.NewsID,
		).WillReturnRows(rows)

		updatedNews, err := newsRepo.Update(context.Background(), news)

		require.NoError(t, err)
		require.NotNil(t, updateNews)
		require.Equal(t, updatedNews, news)
	})
}

func TestNewsRepo_Delete(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	t.Run("Delete", func(t *testing.T) {
		newsUID := uuid.New()
		mock.ExpectExec(deleteNews).WithArgs(newsUID).WillReturnResult(sqlmock.NewResult(1, 1))

		err := newsRepo.Delete(context.Background(), newsUID)

		require.NoError(t, err)
	})
}

func TestPublishedOnlyFilter_SQLRegression(t *testing.T) {
	t.Parallel()

	t.Run("baseListQuery_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, baseListQuery, "WHERE status = 'published'",
			"baseListQuery SQL should filter only published status. Got: %s", baseListQuery)
		require.Contains(t, baseListQuery, "SELECT news_id, author_id, title, content, image_url, category, status",
			"baseListQuery SQL should select status field")
	})

	t.Run("baseCountQuery_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, baseCountQuery, "WHERE status = 'published'",
			"baseCountQuery SQL should filter only published status. Got: %s", baseCountQuery)
		require.Equal(t, "SELECT COUNT(news_id) FROM news WHERE status = 'published'", baseCountQuery,
			"baseCountQuery should be exactly filtering published news")
	})

	t.Run("FindByTitleCount_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, findByTitleCount, "WHERE status = 'published'",
			"findByTitleCount SQL should filter only published status. Got: %s", findByTitleCount)
		require.Contains(t, findByTitleCount, "title ILIKE",
			"findByTitleCount SQL should search by title")
		require.Contains(t, findByTitleCount, "status = 'published' AND title ILIKE",
			"status filter should come before title filter")
	})

	t.Run("FindByTitle_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, findByTitle, "WHERE status = 'published'",
			"findByTitle SQL should filter only published status. Got: %s", findByTitle)
		require.Contains(t, findByTitle, "SELECT news_id, author_id, title, content, image_url, category, status",
			"findByTitle SQL should select status field")
		require.Contains(t, findByTitle, "title ILIKE",
			"findByTitle SQL should search by title")
		require.Contains(t, findByTitle, "status = 'published' AND title ILIKE",
			"status filter should come before title filter")
	})
}

func TestPublishedOnlyFilter_DraftExcluded_Regression(t *testing.T) {
	t.Parallel()

	t.Run("GetNews_DraftNotCountedInResults", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		publishedNews := &models.News{
			NewsID:  uuid.New(),
			Title:   "Published news",
			Content: "Published content",
			Status:  models.NewsStatusPublished,
		}

		countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published'`).WillReturnRows(countRows)

		newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
			AddRow(publishedNews.NewsID, uuid.New(), publishedNews.Title, publishedNews.Content, nil, nil, publishedNews.Status, publishedNews.UpdatedAt, publishedNews.CreatedAt)

		mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' ORDER BY created_at DESC, news_id DESC OFFSET \$1 LIMIT \$2`).
			WithArgs(0, 10).
			WillReturnRows(newsRows)

		query := &models.NewsQuery{
			Page: 1,
			Size: 10,
		}

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, 1, newsList.TotalCount)
		require.Len(t, newsList.News, 1)
		require.Equal(t, models.NewsStatusPublished, newsList.News[0].Status)
	})
}

func TestNewsRepo_GetNews_WithCategoryFilter(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	category := "tech"

	query := &models.NewsQuery{
		Category: &category,
		Page:     1,
		Size:     10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(5)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1`).
		WithArgs(category).
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(uuid.New(), uuid.New(), "Test News", "Test Content", nil, category, models.NewsStatusPublished, time.Now(), time.Now())

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND category = \$1 ORDER BY created_at DESC, news_id DESC OFFSET \$2 LIMIT \$3`).
		WithArgs(category, 0, 10).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 5, newsList.TotalCount)
	require.Len(t, newsList.News, 1)
}

func TestNewsRepo_GetNews_WithKeywordFilter(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	keyword := "golang"

	query := &models.NewsQuery{
		Keyword: &keyword,
		Page:    1,
		Size:    10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(10)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND \(title ILIKE \$1 OR content ILIKE \$1\)`).
		WithArgs("%golang%").
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(uuid.New(), uuid.New(), "Golang News", "Golang Content", nil, nil, models.NewsStatusPublished, time.Now(), time.Now())

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND \(title ILIKE \$1 OR content ILIKE \$1\) ORDER BY created_at DESC, news_id DESC OFFSET \$2 LIMIT \$3`).
		WithArgs("%golang%", 0, 10).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 10, newsList.TotalCount)
}

func TestNewsRepo_GetNews_WithTimeRangeFilter(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	fromTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

	query := &models.NewsQuery{
		CreateFrom: &fromTime,
		CreateTo:   &toTime,
		Page:       1,
		Size:       10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(25)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND created_at >= \$1 AND created_at <= \$2`).
		WithArgs(fromTime, toTime).
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(uuid.New(), uuid.New(), "2024 News", "2024 Content", nil, nil, models.NewsStatusPublished, time.Now(), time.Now())

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND created_at >= \$1 AND created_at <= \$2 ORDER BY created_at DESC, news_id DESC OFFSET \$3 LIMIT \$4`).
		WithArgs(fromTime, toTime, 0, 10).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 25, newsList.TotalCount)
}

func TestNewsRepo_GetNews_WithMultipleFilters(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	category := "tech"
	keyword := "golang"

	query := &models.NewsQuery{
		Category: &category,
		Keyword:  &keyword,
		Page:     2,
		Size:     20,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(30)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1 AND \(title ILIKE \$2 OR content ILIKE \$2\)`).
		WithArgs(category, "%golang%").
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(uuid.New(), uuid.New(), "Golang Tech News", "Golang Tech Content", nil, category, models.NewsStatusPublished, time.Now(), time.Now())

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND category = \$1 AND \(title ILIKE \$2 OR content ILIKE \$2\) ORDER BY created_at DESC, news_id DESC OFFSET \$3 LIMIT \$4`).
		WithArgs(category, "%golang%", 20, 20).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 30, newsList.TotalCount)
	require.Equal(t, 2, newsList.Page)
	require.Equal(t, 20, newsList.Size)
}

func TestNewsRepo_GetNews_EmptyResults(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	category := "nonexistent"

	query := &models.NewsQuery{
		Category: &category,
		Page:     1,
		Size:     10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1`).
		WithArgs(category).
		WillReturnRows(countRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 0, newsList.TotalCount)
	require.Equal(t, 0, newsList.TotalPages)
	require.False(t, newsList.HasMore)
	require.Len(t, newsList.News, 0)
}

func TestNewsRepo_GetNews_StableSorting(t *testing.T) {
	t.Parallel()

	t.Run("ShouldUseStableSortByCreatedAtAndNewsID", func(t *testing.T) {
		require.Contains(t, orderByClause, "ORDER BY created_at DESC, news_id DESC",
			"Stable sorting should be by created_at DESC and news_id DESC")
	})
}

func TestNewsRepo_GetNews_PaginationCalculation(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	query := &models.NewsQuery{
		Page: 1,
		Size: 10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(25)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published'`).
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"})
	for i := 0; i < 10; i++ {
		newsRows.AddRow(uuid.New(), uuid.New(), fmt.Sprintf("News %d", i+1), fmt.Sprintf("Content %d", i+1), nil, nil, models.NewsStatusPublished, time.Now(), time.Now())
	}

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' ORDER BY created_at DESC, news_id DESC OFFSET \$1 LIMIT \$2`).
		WithArgs(0, 10).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 25, newsList.TotalCount)
	require.Equal(t, 3, newsList.TotalPages)
	require.Equal(t, 1, newsList.Page)
	require.Equal(t, 10, newsList.Size)
	require.True(t, newsList.HasMore)
	require.Len(t, newsList.News, 10)
}

func TestNewsRepo_GetNews_CombinedFilters_ParameterOrder(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	category := "tech"
	authorID := uuid.New()
	keyword := "golang"
	fromTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

	query := &models.NewsQuery{
		Category:   &category,
		AuthorID:   &authorID,
		Keyword:    &keyword,
		CreateFrom: &fromTime,
		CreateTo:   &toTime,
		Page:       1,
		Size:       10,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(5)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1 AND author_id = \$2 AND \(title ILIKE \$3 OR content ILIKE \$3\) AND created_at >= \$4 AND created_at <= \$5`).
		WithArgs(category, authorID, "%golang%", fromTime, toTime).
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(uuid.New(), authorID, "Golang Tech News", "Golang Tech Content", nil, category, models.NewsStatusPublished, time.Now(), time.Now())

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND category = \$1 AND author_id = \$2 AND \(title ILIKE \$3 OR content ILIKE \$3\) AND created_at >= \$4 AND created_at <= \$5 ORDER BY created_at DESC, news_id DESC OFFSET \$6 LIMIT \$7`).
		WithArgs(category, authorID, "%golang%", fromTime, toTime, 0, 10).
		WillReturnRows(newsRows)

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 5, newsList.TotalCount)
	require.Equal(t, 1, newsList.TotalPages)
	require.Equal(t, 1, newsList.Page)
	require.Equal(t, 10, newsList.Size)
	require.Len(t, newsList.News, 1)
}

func TestNewsRepo_GetNews_TotalCountIndependent(t *testing.T) {
	t.Parallel()

	t.Run("TotalCountShouldReflectAllMatchingRecords", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		category := "tech"

		query := &models.NewsQuery{
			Category: &category,
			Page:     1,
			Size:     10,
		}

		totalMatchingRecords := 100
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(totalMatchingRecords)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1`).
			WithArgs(category).
			WillReturnRows(countRows)

		newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"})
		for i := 0; i < 10; i++ {
			newsRows.AddRow(uuid.New(), uuid.New(), fmt.Sprintf("News %d", i+1), fmt.Sprintf("Content %d", i+1), nil, category, models.NewsStatusPublished, time.Now(), time.Now())
		}

		mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND category = \$1 ORDER BY created_at DESC, news_id DESC OFFSET \$2 LIMIT \$3`).
			WithArgs(category, 0, 10).
			WillReturnRows(newsRows)

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, totalMatchingRecords, newsList.TotalCount, "TotalCount should be 100, not limited by page size")
		require.Equal(t, 10, newsList.TotalPages)
		require.Len(t, newsList.News, 10, "News should be limited by page size")
	})

	t.Run("TotalPagesShouldUseTotalCountNotPageResults", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		keyword := "test"

		query := &models.NewsQuery{
			Keyword: &keyword,
			Page:    2,
			Size:    5,
		}

		totalMatchingRecords := 23
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(totalMatchingRecords)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND \(title ILIKE \$1 OR content ILIKE \$1\)`).
			WithArgs("%test%").
			WillReturnRows(countRows)

		newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"})
		for i := 0; i < 5; i++ {
			newsRows.AddRow(uuid.New(), uuid.New(), fmt.Sprintf("News %d", i+1), fmt.Sprintf("Content %d", i+1), nil, nil, models.NewsStatusPublished, time.Now(), time.Now())
		}

		mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' AND \(title ILIKE \$1 OR content ILIKE \$1\) ORDER BY created_at DESC, news_id DESC OFFSET \$2 LIMIT \$3`).
			WithArgs("%test%", 5, 5).
			WillReturnRows(newsRows)

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, totalMatchingRecords, newsList.TotalCount)
		require.Equal(t, 5, newsList.TotalPages, "TotalPages should be ceil(23/5) = 5")
	})
}

func TestNewsRepo_GetNews_EmptyResults_Stable(t *testing.T) {
	t.Parallel()

	t.Run("EmptyResultsWithCategoryFilter", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		category := "nonexistent"

		query := &models.NewsQuery{
			Category: &category,
			Page:     1,
			Size:     10,
		}

		countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1`).
			WithArgs(category).
			WillReturnRows(countRows)

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, 0, newsList.TotalCount)
		require.Equal(t, 0, newsList.TotalPages)
		require.Equal(t, 1, newsList.Page)
		require.Equal(t, 10, newsList.Size)
		require.False(t, newsList.HasMore)
		require.NotNil(t, newsList.News)
		require.Len(t, newsList.News, 0)
	})

	t.Run("EmptyResultsWithTimeRange", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		fromTime := time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC)
		toTime := time.Date(2050, 12, 31, 23, 59, 59, 0, time.UTC)

		query := &models.NewsQuery{
			CreateFrom: &fromTime,
			CreateTo:   &toTime,
			Page:       2,
			Size:       20,
		}

		countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND created_at >= \$1 AND created_at <= \$2`).
			WithArgs(fromTime, toTime).
			WillReturnRows(countRows)

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, 0, newsList.TotalCount)
		require.Equal(t, 0, newsList.TotalPages)
		require.Equal(t, 2, newsList.Page)
		require.Equal(t, 20, newsList.Size)
		require.False(t, newsList.HasMore)
		require.NotNil(t, newsList.News)
		require.Len(t, newsList.News, 0)
	})

	t.Run("EmptyResultsWithAllFilters", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer sqlxDB.Close()

		newsRepo := NewNewsRepository(sqlxDB)

		category := "empty"
		authorID := uuid.New()
		keyword := "nonexistentkeyword"

		query := &models.NewsQuery{
			Category: &category,
			AuthorID: &authorID,
			Keyword:  &keyword,
			Page:     1,
			Size:     50,
		}

		countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
		mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published' AND category = \$1 AND author_id = \$2 AND \(title ILIKE \$3 OR content ILIKE \$3\)`).
			WithArgs(category, authorID, "%nonexistentkeyword%").
			WillReturnRows(countRows)

		newsList, err := newsRepo.GetNews(context.Background(), query)
		require.NoError(t, err)
		require.Equal(t, 0, newsList.TotalCount)
		require.Equal(t, 0, newsList.TotalPages)
		require.Equal(t, 1, newsList.Page)
		require.Equal(t, 50, newsList.Size)
		require.False(t, newsList.HasMore)
		require.NotNil(t, newsList.News)
		require.Len(t, newsList.News, 0)
	})
}

func TestNewsRepo_SearchByTitle_DraftExcluded(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	publishedNews := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published news with search keyword",
		Content: "Published content",
		Status:  models.NewsStatusPublished,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM news WHERE status = 'published' AND title ILIKE`).
		WithArgs("keyword").
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(publishedNews.NewsID, uuid.New(), publishedNews.Title, publishedNews.Content, nil, nil, publishedNews.Status, publishedNews.UpdatedAt, publishedNews.CreatedAt)

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at FROM news WHERE status = 'published' AND title ILIKE`).
		WithArgs("keyword", 0, 10).
		WillReturnRows(newsRows)

	query := &utils.PaginationQuery{
		Page: 1,
		Size: 10,
	}

	newsList, err := newsRepo.SearchByTitle(context.Background(), "keyword", query)
	require.NoError(t, err)
	require.Equal(t, 1, newsList.TotalCount)
	require.Len(t, newsList.News, 1)
	require.Equal(t, models.NewsStatusPublished, newsList.News[0].Status)
}

func TestNewsRepo_StatusBoundary_GetNews_MixedStatusExcludesDraft(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	defer sqlxDB.Close()

	newsRepo := NewNewsRepository(sqlxDB)

	publishedNews1 := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published News 1",
		Content: "Content 1",
		Status:  models.NewsStatusPublished,
	}

	publishedNews2 := &models.News{
		NewsID:  uuid.New(),
		Title:   "Published News 2",
		Content: "Content 2",
		Status:  models.NewsStatusPublished,
	}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)
	mock.ExpectQuery(`SELECT COUNT\(news_id\) FROM news WHERE status = 'published'`).
		WillReturnRows(countRows)

	newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
		AddRow(publishedNews1.NewsID, uuid.New(), publishedNews1.Title, publishedNews1.Content, nil, nil, publishedNews1.Status, publishedNews1.UpdatedAt, publishedNews1.CreatedAt).
		AddRow(publishedNews2.NewsID, uuid.New(), publishedNews2.Title, publishedNews2.Content, nil, nil, publishedNews2.Status, publishedNews2.UpdatedAt, publishedNews2.CreatedAt)

	mock.ExpectQuery(`SELECT news_id, author_id, title, content, image_url, category, status, updated_at, created_at 
				FROM news 
				WHERE status = 'published' ORDER BY created_at DESC, news_id DESC OFFSET \$1 LIMIT \$2`).
		WithArgs(0, 10).
		WillReturnRows(newsRows)

	query := &models.NewsQuery{
		Page: 1,
		Size: 10,
	}

	newsList, err := newsRepo.GetNews(context.Background(), query)
	require.NoError(t, err)
	require.Equal(t, 2, newsList.TotalCount)
	require.Len(t, newsList.News, 2)
	for _, n := range newsList.News {
		require.Equal(t, models.NewsStatusPublished, n.Status, "All returned news should be published")
	}
}
