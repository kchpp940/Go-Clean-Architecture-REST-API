package models

import (
	"time"

	"github.com/google/uuid"
)

type NewsStatus string

const (
	NewsStatusDraft     NewsStatus = "draft"
	NewsStatusPublished NewsStatus = "published"
)

func (s NewsStatus) IsValid() bool {
	switch s {
	case NewsStatusDraft, NewsStatusPublished:
		return true
	default:
		return false
	}
}

// News base model
type News struct {
	NewsID    uuid.UUID  `json:"news_id" db:"news_id" validate:"omitempty,uuid"`
	AuthorID  uuid.UUID  `json:"author_id,omitempty" db:"author_id" validate:"required"`
	Title     string     `json:"title" db:"title" validate:"required,gte=10"`
	Content   string     `json:"content" db:"content" validate:"required,gte=20"`
	ImageURL  *string    `json:"image_url,omitempty" db:"image_url" validate:"omitempty,lte=512,url"`
	Category  *string    `json:"category,omitempty" db:"category" validate:"omitempty,lte=10"`
	Status    NewsStatus `json:"status" db:"status" validate:"omitempty,oneof=draft published"`
	CreatedAt time.Time  `json:"created_at,omitempty" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at,omitempty" db:"updated_at"`
}

// CreateNewsRequest - DTO for creating news (status not exposed to client)
type CreateNewsRequest struct {
	Title    string  `json:"title" validate:"required,gte=10"`
	Content  string  `json:"content" validate:"required,gte=20"`
	ImageURL *string `json:"image_url,omitempty" validate:"omitempty,lte=512,url"`
	Category *string `json:"category,omitempty" validate:"omitempty,lte=10"`
}

// UpdateNewsRequest - DTO for updating news (status not exposed to client)
type UpdateNewsRequest struct {
	Title    string  `json:"title" validate:"omitempty,gte=10"`
	Content  string  `json:"content" validate:"omitempty,gte=20"`
	ImageURL *string `json:"image_url,omitempty" validate:"omitempty,lte=512,url"`
	Category *string `json:"category,omitempty" validate:"omitempty,lte=10"`
}

// All News response
type NewsList struct {
	TotalCount int     `json:"total_count"`
	TotalPages int     `json:"total_pages"`
	Page       int     `json:"page"`
	Size       int     `json:"size"`
	HasMore    bool    `json:"has_more"`
	News       []*News `json:"news"`
}

// News base
type NewsBase struct {
	NewsID    uuid.UUID  `json:"news_id" db:"news_id" validate:"omitempty,uuid"`
	AuthorID  uuid.UUID  `json:"author_id" db:"author_id" validate:"omitempty,uuid"`
	Title     string     `json:"title" db:"title" validate:"required,gte=10"`
	Content   string     `json:"content" db:"content" validate:"required,gte=20"`
	ImageURL  *string    `json:"image_url,omitempty" db:"image_url" validate:"omitempty,lte=512,url"`
	Category  *string    `json:"category,omitempty" db:"category" validate:"omitempty,lte=10"`
	Status    NewsStatus `json:"status" db:"status"`
	Author    string     `json:"author" db:"author"`
	UpdatedAt time.Time  `json:"updated_at,omitempty" db:"updated_at"`
}

// NewsQuery - 新闻查询筛选参数
type NewsQuery struct {
	Category   *string    `json:"category,omitempty"`
	AuthorID   *uuid.UUID `json:"author_id,omitempty"`
	Keyword    *string    `json:"keyword,omitempty"`
	CreateFrom *time.Time `json:"create_from,omitempty"`
	CreateTo   *time.Time `json:"create_to,omitempty"`
	Page       int        `json:"page" default:"1"`
	Size       int        `json:"size" default:"10"`
}
