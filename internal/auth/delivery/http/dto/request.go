package dto

import (
	"time"
)

type RegisterRequest struct {
	FirstName   string     `json:"first_name" validate:"required,lte=30"`
	LastName    string     `json:"last_name" validate:"required,lte=30"`
	Email       string     `json:"email" validate:"required,lte=60,email"`
	Password    string     `json:"password" validate:"required,gte=6"`
	About       *string    `json:"about,omitempty" validate:"omitempty,lte=1024"`
	Avatar      *string    `json:"avatar,omitempty" validate:"omitempty,lte=512,url"`
	PhoneNumber *string    `json:"phone_number,omitempty" validate:"omitempty,lte=20"`
	Address     *string    `json:"address,omitempty" validate:"omitempty,lte=250"`
	City        *string    `json:"city,omitempty" validate:"omitempty,lte=24"`
	Country     *string    `json:"country,omitempty" validate:"omitempty,lte=24"`
	Gender      *string    `json:"gender,omitempty" validate:"omitempty,lte=10"`
	Postcode    *int       `json:"postcode,omitempty" validate:"omitempty"`
	Birthday    *time.Time `json:"birthday,omitempty" validate:"omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,lte=60,email"`
	Password string `json:"password" validate:"required,gte=6"`
}

type UpdateUserRequest struct {
	FirstName   string     `json:"first_name,omitempty" validate:"omitempty,lte=30"`
	LastName    string     `json:"last_name,omitempty" validate:"omitempty,lte=30"`
	Email       string     `json:"email,omitempty" validate:"omitempty,lte=60,email"`
	About       *string    `json:"about,omitempty" validate:"omitempty,lte=1024"`
	Avatar      *string    `json:"avatar,omitempty" validate:"omitempty,lte=512,url"`
	PhoneNumber *string    `json:"phone_number,omitempty" validate:"omitempty,lte=20"`
	Address     *string    `json:"address,omitempty" validate:"omitempty,lte=250"`
	City        *string    `json:"city,omitempty" validate:"omitempty,lte=24"`
	Country     *string    `json:"country,omitempty" validate:"omitempty,lte=24"`
	Gender      *string    `json:"gender,omitempty" validate:"omitempty,lte=10"`
	Postcode    *int       `json:"postcode,omitempty" validate:"omitempty"`
	Birthday    *time.Time `json:"birthday,omitempty" validate:"omitempty"`
}
