package models

import (
	"time"

	"github.com/google/uuid"
)

// Session model
type Session struct {
	SessionID      string    `json:"session_id" redis:"session_id"`
	UserID         uuid.UUID `json:"user_id" redis:"user_id"`
	DeviceName     string    `json:"device_name,omitempty" redis:"device_name"`
	IPAddress      string    `json:"ip_address,omitempty" redis:"ip_address"`
	UserAgent      string    `json:"user_agent,omitempty" redis:"user_agent"`
	LastActiveTime time.Time `json:"last_active_time" redis:"last_active_time"`
	CreatedAt      time.Time `json:"created_at,omitempty" redis:"created_at"`
}

// SessionList is a list of sessions with metadata
type SessionList struct {
	TotalCount int        `json:"total_count"`
	Sessions   []*Session `json:"sessions"`
}
