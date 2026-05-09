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

	columnListPattern := regexp.MustCompile(`INSERT INTO news \(([^)]+)\)`)
	columnMatch := columnListPattern.FindStringSubmatch(createNews)
	require.Len(t, columnMatch, 2, "Should find column list in INSERT statement: %s", createNews)
	columnList := columnMatch[1]

	columns := splitByTopLevelCommas(columnList)
	imageURLColIndex := -1
	categoryColIndex := -1
	for i, col := range columns {
		col = strings.TrimSpace(col)
		if col == "image_url" {
			imageURLColIndex = i
		}
		if col == "category" {
			categoryColIndex = i
		}
	}

	require.NotEqual(t, -1, imageURLColIndex, "image_url should be in column list, columns: %v", columns)
	require.NotEqual(t, -1, categoryColIndex, "category should be in column list, columns: %v", columns)
	require.Less(t, imageURLColIndex, categoryColIndex,
		"image_url (index %d) should appear before category (index %d) in column list",
		imageURLColIndex, categoryColIndex)

	valuesPattern := regexp.MustCompile(`VALUES \((.+?)\)\s*(?:RETURNING|$)`)
	valuesMatch := valuesPattern.FindStringSubmatch(createNews)
	require.Len(t, valuesMatch, 2, "Should find VALUES clause in: %s", createNews)
	valuesList := valuesMatch[1]

	valuePlaceholders := splitByTopLevelCommas(valuesList)
	require.GreaterOrEqual(t, len(valuePlaceholders), 5,
		"VALUES should have at least 5 placeholders, got: %v", valuePlaceholders)

	imageURLValueIndex := imageURLColIndex
	categoryValueIndex := categoryColIndex

	require.Less(t, imageURLValueIndex, len(valuePlaceholders),
		"image_url index %d should be within VALUES range %d", imageURLValueIndex, len(valuePlaceholders))
	require.Less(t, categoryValueIndex, len(valuePlaceholders),
		"category index %d should be within VALUES range %d", categoryValueIndex, len(valuePlaceholders))

	imageURLValue := valuePlaceholders[imageURLValueIndex]
	categoryValue := valuePlaceholders[categoryValueIndex]

	require.Contains(t, imageURLValue, "$4",
		"image_url (column index %d) should map to placeholder $4, got: %s",
		imageURLValueIndex, imageURLValue)
	require.Contains(t, categoryValue, "$5",
		"category (column index %d) should map to placeholder $5, got: %s",
		categoryValueIndex, categoryValue)

	require.NotEqual(t, imageURLValue, categoryValue,
		"image_url and category should use different placeholder expressions")

	placeholder4Count := strings.Count(createNews, "$4")
	placeholder5Count := strings.Count(createNews, "$5")
	require.Equal(t, 1, placeholder4Count, "$4 should appear exactly once, not shared. SQL: %s", createNews)
	require.Equal(t, 1, placeholder5Count, "$5 should appear exactly once, not shared. SQL: %s", createNews)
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

		newsUID := uuid.New()
		rows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category"}).
			AddRow(newsUID, authorUID, title, content, imageURL, category)

		news := &models.News{
			AuthorID: authorUID,
			Title:    title,
			Content:  content,
			ImageURL: &imageURL,
			Category: &category,
		}

		mock.ExpectQuery(createNews).
			WithArgs(news.AuthorID, news.Title, news.Content, news.ImageURL, news.Category).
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
	})

	t.Run("Create_WithWrongParameterOrder_Regression", func(t *testing.T) {
		authorUID := uuid.New()
		title := "Test news title"
		content := "Test news content"
		imageURL := "https://example.com/correct-image.jpg"
		category := "correct-category"

		newsUID := uuid.New()
		rows := sqlmock.NewRows([]string{"news_id", "author_id", "title", "content", "image_url", "category"}).
			AddRow(newsUID, authorUID, title, content, imageURL, category)

		news := &models.News{
			AuthorID: authorUID,
			Title:    title,
			Content:  content,
			ImageURL: &imageURL,
			Category: &category,
		}

		mock.ExpectQuery(createNews).
			WithArgs(
				news.AuthorID,
				news.Title,
				news.Content,
				news.ImageURL,
				news.Category,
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

		rows := sqlmock.NewRows([]string{"news_id", "title", "content"}).AddRow(newsUID, title, content)

		news := &models.News{
			NewsID:  newsUID,
			Title:   title,
			Content: content,
		}

		mock.ExpectQuery(updateNews).WithArgs(news.Title,
			news.Content,
			news.ImageURL,
			news.Category,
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
