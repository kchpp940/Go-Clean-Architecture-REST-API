package dto

import (
	"time"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

type NewsResponse struct {
	NewsID    uuid.UUID         `json:"news_id"`
	AuthorID  uuid.UUID         `json:"author_id"`
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	ImageURL  *string           `json:"image_url,omitempty"`
	Category  *string           `json:"category,omitempty"`
	Status    models.NewsStatus `json:"status"`
	CreatedAt time.Time         `json:"created_at,omitempty"`
	UpdatedAt time.Time         `json:"updated_at,omitempty"`
}

type NewsBaseResponse struct {
	NewsID    uuid.UUID         `json:"news_id"`
	AuthorID  uuid.UUID         `json:"author_id"`
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	ImageURL  *string           `json:"image_url,omitempty"`
	Category  *string           `json:"category,omitempty"`
	Status    models.NewsStatus `json:"status"`
	Author    string            `json:"author"`
	UpdatedAt time.Time         `json:"updated_at,omitempty"`
}

type NewsListResponse struct {
	TotalCount int                 `json:"total_count"`
	TotalPages int                 `json:"total_pages"`
	Page       int                 `json:"page"`
	Size       int                 `json:"size"`
	HasMore    bool                `json:"has_more"`
	News       []*NewsBaseResponse `json:"news"`
}
