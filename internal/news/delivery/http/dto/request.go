package dto

type CreateNewsRequest struct {
	Title    string  `json:"title" validate:"required,gte=10"`
	Content  string  `json:"content" validate:"required,gte=20"`
	ImageURL *string `json:"image_url,omitempty" validate:"omitempty,lte=512,url"`
	Category *string `json:"category,omitempty" validate:"omitempty,lte=10"`
}

type UpdateNewsRequest struct {
	Title    string  `json:"title,omitempty" validate:"omitempty,gte=10"`
	Content  string  `json:"content,omitempty" validate:"omitempty,gte=20"`
	ImageURL *string `json:"image_url,omitempty" validate:"omitempty,lte=512,url"`
	Category *string `json:"category,omitempty" validate:"omitempty,lte=10"`
}

type NewsQuery struct {
	Category   *string `json:"category,omitempty"`
	AuthorID   *string `json:"author_id,omitempty"`
	Keyword    *string `json:"keyword,omitempty"`
	CreateFrom *string `json:"create_from,omitempty"`
	CreateTo   *string `json:"create_to,omitempty"`
	Page       int     `json:"page" default:"1"`
	Size       int     `json:"size" default:"10"`
}
