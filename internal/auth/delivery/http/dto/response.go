package dto

import (
	"time"

	"github.com/google/uuid"
)

type UserResponse struct {
	UserID      uuid.UUID  `json:"user_id"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Email       string     `json:"email,omitempty"`
	Role        *string    `json:"role,omitempty"`
	About       *string    `json:"about,omitempty"`
	Avatar      *string    `json:"avatar,omitempty"`
	PhoneNumber *string    `json:"phone_number,omitempty"`
	Address     *string    `json:"address,omitempty"`
	City        *string    `json:"city,omitempty"`
	Country     *string    `json:"country,omitempty"`
	Gender      *string    `json:"gender,omitempty"`
	Postcode    *int       `json:"postcode,omitempty"`
	Birthday    *time.Time `json:"birthday,omitempty"`
	CreatedAt   time.Time  `json:"created_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at,omitempty"`
	LoginDate   time.Time  `json:"login_date"`
}

type UserWithTokenResponse struct {
	User  *UserResponse `json:"user"`
	Token string        `json:"token"`
}

type UsersListResponse struct {
	TotalCount int             `json:"total_count"`
	TotalPages int             `json:"total_pages"`
	Page       int             `json:"page"`
	Size       int             `json:"size"`
	HasMore    bool            `json:"has_more"`
	Users      []*UserResponse `json:"users"`
}

type SessionResponse struct {
	SessionID      string    `json:"session_id"`
	UserID         uuid.UUID `json:"user_id"`
	DeviceName     string    `json:"device_name,omitempty"`
	IPAddress      string    `json:"ip_address,omitempty"`
	UserAgent      string    `json:"user_agent,omitempty"`
	LastActiveTime time.Time `json:"last_active_time"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
}

type SessionListResponse struct {
	TotalCount int                `json:"total_count"`
	Sessions   []*SessionResponse `json:"sessions"`
}
