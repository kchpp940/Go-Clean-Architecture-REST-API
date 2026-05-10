package dto

import (
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

func CreateCommentRequestToModel(req *CreateCommentRequest, authorID uuid.UUID) *models.Comment {
	return &models.Comment{
		AuthorID: authorID,
		NewsID:   req.NewsID,
		ParentID: req.ParentID,
		Message:  req.Message,
	}
}

func UpdateCommentRequestToModel(commentID uuid.UUID, req *UpdateCommentRequest) *models.Comment {
	return &models.Comment{
		CommentID: commentID,
		Message:   req.Message,
	}
}

func CommentToResponse(comment *models.Comment) *CommentResponse {
	if comment == nil {
		return nil
	}
	return &CommentResponse{
		CommentID: comment.CommentID,
		AuthorID:  comment.AuthorID,
		NewsID:    comment.NewsID,
		ParentID:  comment.ParentID,
		Message:   comment.Message,
		Likes:     comment.Likes,
		Status:    comment.Status,
		CreatedAt: comment.CreatedAt,
		UpdatedAt: comment.UpdatedAt,
	}
}

func CommentBaseToResponse(cb *models.CommentBase) *CommentBaseResponse {
	if cb == nil {
		return nil
	}

	replies := make([]*CommentBaseResponse, 0, len(cb.Replies))
	for _, r := range cb.Replies {
		replies = append(replies, CommentBaseToResponse(r))
	}

	return &CommentBaseResponse{
		CommentID: cb.CommentID,
		AuthorID:  cb.AuthorID,
		ParentID:  cb.ParentID,
		Author:    cb.Author,
		AvatarURL: cb.AvatarURL,
		Message:   cb.Message,
		Likes:     cb.Likes,
		Status:    cb.Status,
		UpdatedAt: cb.UpdatedAt,
		Replies:   replies,
	}
}

func CommentsListToResponse(list *models.CommentsList) *CommentsListResponse {
	if list == nil {
		return nil
	}

	comments := make([]*CommentBaseResponse, 0, len(list.Comments))
	for _, c := range list.Comments {
		comments = append(comments, CommentBaseToResponse(c))
	}

	return &CommentsListResponse{
		TotalCount: list.TotalCount,
		TotalPages: list.TotalPages,
		Page:       list.Page,
		Size:       list.Size,
		HasMore:    list.HasMore,
		Comments:   comments,
	}
}
