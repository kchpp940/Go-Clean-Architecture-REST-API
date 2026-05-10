package dto

import (
	"time"

	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

type CommentResponse struct {
	CommentID uuid.UUID            `json:"comment_id"`
	AuthorID  uuid.UUID            `json:"author_id"`
	NewsID    uuid.UUID            `json:"news_id"`
	ParentID  *uuid.UUID           `json:"parent_id,omitempty"`
	Message   string               `json:"message"`
	Likes     int64                `json:"likes"`
	Status    models.CommentStatus `json:"status"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
}

type CommentBaseResponse struct {
	CommentID uuid.UUID              `json:"comment_id"`
	AuthorID  uuid.UUID              `json:"author_id"`
	ParentID  *uuid.UUID             `json:"parent_id,omitempty"`
	Author    string                 `json:"author"`
	AvatarURL *string                `json:"avatar_url"`
	Message   string                 `json:"message"`
	Likes     int64                  `json:"likes"`
	Status    models.CommentStatus   `json:"status"`
	UpdatedAt time.Time              `json:"updated_at"`
	Replies   []*CommentBaseResponse `json:"replies,omitempty"`
}

type CommentsListResponse struct {
	TotalCount int                    `json:"total_count"`
	TotalPages int                    `json:"total_pages"`
	Page       int                    `json:"page"`
	Size       int                    `json:"size"`
	HasMore    bool                   `json:"has_more"`
	Comments   []*CommentBaseResponse `json:"comments"`
}
