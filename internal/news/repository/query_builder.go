package repository

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AleksK1NG/api-mc/internal/models"
)

type NewsQueryBuilder struct {
	conditions []string
	args       []interface{}
	argIndex   int
	orderBy    string
	limit      int
	offset     int
}

func NewNewsQueryBuilder() *NewsQueryBuilder {
	return &NewsQueryBuilder{
		conditions: make([]string, 0),
		args:       make([]interface{}, 0),
		argIndex:   1,
	}
}

func (qb *NewsQueryBuilder) WithCategory(category *string) *NewsQueryBuilder {
	if category != nil && *category != "" {
		qb.conditions = append(qb.conditions, fmt.Sprintf("category = $%d", qb.argIndex))
		qb.args = append(qb.args, *category)
		qb.argIndex++
	}
	return qb
}

func (qb *NewsQueryBuilder) WithAuthorID(authorID *uuid.UUID) *NewsQueryBuilder {
	if authorID != nil {
		qb.conditions = append(qb.conditions, fmt.Sprintf("author_id = $%d", qb.argIndex))
		qb.args = append(qb.args, *authorID)
		qb.argIndex++
	}
	return qb
}

func (qb *NewsQueryBuilder) WithKeyword(keyword *string) *NewsQueryBuilder {
	if keyword != nil && *keyword != "" {
		qb.conditions = append(qb.conditions, fmt.Sprintf("(title ILIKE $%d OR content ILIKE $%d)", qb.argIndex, qb.argIndex))
		qb.args = append(qb.args, "%"+*keyword+"%")
		qb.argIndex++
	}
	return qb
}

func (qb *NewsQueryBuilder) WithCreateFrom(createFrom *time.Time) *NewsQueryBuilder {
	if createFrom != nil {
		qb.conditions = append(qb.conditions, fmt.Sprintf("created_at >= $%d", qb.argIndex))
		qb.args = append(qb.args, *createFrom)
		qb.argIndex++
	}
	return qb
}

func (qb *NewsQueryBuilder) WithCreateTo(createTo *time.Time) *NewsQueryBuilder {
	if createTo != nil {
		qb.conditions = append(qb.conditions, fmt.Sprintf("created_at <= $%d", qb.argIndex))
		qb.args = append(qb.args, *createTo)
		qb.argIndex++
	}
	return qb
}

func (qb *NewsQueryBuilder) WithOrderBy(orderBy string) *NewsQueryBuilder {
	qb.orderBy = orderBy
	return qb
}

func (qb *NewsQueryBuilder) WithLimit(limit int) *NewsQueryBuilder {
	qb.limit = limit
	return qb
}

func (qb *NewsQueryBuilder) WithOffset(offset int) *NewsQueryBuilder {
	qb.offset = offset
	return qb
}

func (qb *NewsQueryBuilder) BuildFromQuery(query *models.NewsQuery) *NewsQueryBuilder {
	return qb.
		WithCategory(query.Category).
		WithAuthorID(query.AuthorID).
		WithKeyword(query.Keyword).
		WithCreateFrom(query.CreateFrom).
		WithCreateTo(query.CreateTo)
}

func (qb *NewsQueryBuilder) BuildCountQuery(baseCountQuery string) (string, []interface{}) {
	return baseCountQuery + qb.buildWhereClause(), qb.args
}

func (qb *NewsQueryBuilder) BuildListQuery(baseListQuery string, orderByClause string) (string, []interface{}) {
	offsetIdx := qb.argIndex
	limitIdx := qb.argIndex + 1
	query := baseListQuery + qb.buildWhereClause() + orderByClause + fmt.Sprintf(" OFFSET $%d LIMIT $%d", offsetIdx, limitIdx)
	args := append(qb.args, qb.offset, qb.limit)
	return query, args
}

func (qb *NewsQueryBuilder) buildWhereClause() string {
	if len(qb.conditions) == 0 {
		return ""
	}
	return " AND " + strings.Join(qb.conditions, " AND ")
}
