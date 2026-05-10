package dto

import (
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

func CreateNewsRequestToModels(req *CreateNewsRequest, authorID uuid.UUID) *models.CreateNewsRequest {
	return &models.CreateNewsRequest{
		Title:    req.Title,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		Category: req.Category,
	}
}

func UpdateNewsRequestToModels(req *UpdateNewsRequest) *models.UpdateNewsRequest {
	return &models.UpdateNewsRequest{
		Title:    req.Title,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		Category: req.Category,
	}
}

func NewsToResponse(news *models.News) *NewsResponse {
	if news == nil {
		return nil
	}
	return &NewsResponse{
		NewsID:    news.NewsID,
		AuthorID:  news.AuthorID,
		Title:     news.Title,
		Content:   news.Content,
		ImageURL:  news.ImageURL,
		Category:  news.Category,
		Status:    news.Status,
		CreatedAt: news.CreatedAt,
		UpdatedAt: news.UpdatedAt,
	}
}

func NewsBaseToResponse(nb *models.NewsBase) *NewsBaseResponse {
	if nb == nil {
		return nil
	}
	return &NewsBaseResponse{
		NewsID:    nb.NewsID,
		AuthorID:  nb.AuthorID,
		Title:     nb.Title,
		Content:   nb.Content,
		ImageURL:  nb.ImageURL,
		Category:  nb.Category,
		Status:    nb.Status,
		Author:    nb.Author,
		UpdatedAt: nb.UpdatedAt,
	}
}

func NewsToNewsBaseResponse(news *models.News) *NewsBaseResponse {
	if news == nil {
		return nil
	}
	return &NewsBaseResponse{
		NewsID:    news.NewsID,
		AuthorID:  news.AuthorID,
		Title:     news.Title,
		Content:   news.Content,
		ImageURL:  news.ImageURL,
		Category:  news.Category,
		Status:    news.Status,
		UpdatedAt: news.UpdatedAt,
	}
}

func NewsListToResponse(list *models.NewsList) *NewsListResponse {
	if list == nil {
		return nil
	}

	news := make([]*NewsBaseResponse, 0, len(list.News))
	for _, n := range list.News {
		news = append(news, NewsToNewsBaseResponse(n))
	}

	return &NewsListResponse{
		TotalCount: list.TotalCount,
		TotalPages: list.TotalPages,
		Page:       list.Page,
		Size:       list.Size,
		HasMore:    list.HasMore,
		News:       news,
	}
}
