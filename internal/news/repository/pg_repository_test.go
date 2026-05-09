package repository

import (
	"context"
	"regexp"
	"strings"
	"testing"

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

	t.Run("GetNews_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, getNews, "WHERE status = 'published'",
			"getNews SQL should filter only published status. Got: %s", getNews)
		require.Contains(t, getNews, "SELECT news_id, author_id, title, content, image_url, category, status",
			"getNews SQL should select status field")
	})

	t.Run("GetTotalCount_ShouldFilterPublished", func(t *testing.T) {
		require.Contains(t, getTotalCount, "WHERE status = 'published'",
			"getTotalCount SQL should filter only published status. Got: %s", getTotalCount)
		require.Equal(t, "SELECT COUNT(news_id) FROM news WHERE status = 'published'", getTotalCount,
			"getTotalCount should be exactly filtering published news")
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
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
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
		mock.ExpectQuery(getTotalCount).WillReturnRows(countRows)

		newsRows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category", "status", "updated_at", "created_at"}).
			AddRow(publishedNews.NewsID, uuid.New(), publishedNews.Title, publishedNews.Content, nil, nil, publishedNews.Status, publishedNews.UpdatedAt, publishedNews.CreatedAt)

		mock.ExpectQuery(getNews).
			WithArgs(0, 10).
			WillReturnRows(newsRows)

		pq := &utils.PaginationQuery{
			Size: 10,
			Page: 1,
		}

		newsList, err := newsRepo.GetNews(context.Background(), pq)
		require.NoError(t, err)
		require.Equal(t, 1, newsList.TotalCount)
		require.Len(t, newsList.News, 1)
		require.Equal(t, models.NewsStatusPublished, newsList.News[0].Status)
	})
}
