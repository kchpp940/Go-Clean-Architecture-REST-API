package dto

import (
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

type CreateCommentRequest struct {
	NewsID   uuid.UUID  `json:"news_id" validate:"required"`
	ParentID *uuid.UUID `json:"parent_id,omitempty" validate:"omitempty"`
	Message  string     `json:"message" validate:"required,gte=10"`
}

type UpdateCommentRequest struct {
	Message string `json:"message" validate:"required,gte=10"`
}

type UpdateCommentStatusRequest struct {
	Status models.CommentStatus `json:"status" validate:"required,oneof=pending approved rejected"`
}
