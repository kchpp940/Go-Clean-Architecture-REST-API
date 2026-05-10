package dto

import (
	"github.com/AleksK1NG/api-mc/internal/models"
	"github.com/google/uuid"
)

func RegisterRequestToUser(req *RegisterRequest) *models.User {
	return &models.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		Password:    req.Password,
		About:       req.About,
		Avatar:      req.Avatar,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		City:        req.City,
		Country:     req.Country,
		Gender:      req.Gender,
		Postcode:    req.Postcode,
		Birthday:    req.Birthday,
	}
}

func LoginRequestToUser(req *LoginRequest) *models.User {
	return &models.User{
		Email:    req.Email,
		Password: req.Password,
	}
}

func UpdateUserRequestToUser(userID uuid.UUID, req *UpdateUserRequest) *models.User {
	return &models.User{
		UserID:      userID,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		About:       req.About,
		Avatar:      req.Avatar,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		City:        req.City,
		Country:     req.Country,
		Gender:      req.Gender,
		Postcode:    req.Postcode,
		Birthday:    req.Birthday,
	}
}

func UserToResponse(user *models.User) *UserResponse {
	if user == nil {
		return nil
	}
	return &UserResponse{
		UserID:      user.UserID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		Role:        user.Role,
		About:       user.About,
		Avatar:      user.Avatar,
		PhoneNumber: user.PhoneNumber,
		Address:     user.Address,
		City:        user.City,
		Country:     user.Country,
		Gender:      user.Gender,
		Postcode:    user.Postcode,
		Birthday:    user.Birthday,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		LoginDate:   user.LoginDate,
	}
}

func UserWithTokenToResponse(uwt *models.UserWithToken) *UserWithTokenResponse {
	if uwt == nil {
		return nil
	}
	return &UserWithTokenResponse{
		User:  UserToResponse(uwt.User),
		Token: uwt.Token,
	}
}

func UsersListToResponse(list *models.UsersList) *UsersListResponse {
	if list == nil {
		return nil
	}

	users := make([]*UserResponse, 0, len(list.Users))
	for _, u := range list.Users {
		users = append(users, UserToResponse(u))
	}

	return &UsersListResponse{
		TotalCount: list.TotalCount,
		TotalPages: list.TotalPages,
		Page:       list.Page,
		Size:       list.Size,
		HasMore:    list.HasMore,
		Users:      users,
	}
}

func SessionToResponse(sess *models.Session) *SessionResponse {
	if sess == nil {
		return nil
	}
	return &SessionResponse{
		SessionID:      sess.SessionID,
		UserID:         sess.UserID,
		DeviceName:     sess.DeviceName,
		IPAddress:      sess.IPAddress,
		UserAgent:      sess.UserAgent,
		LastActiveTime: sess.LastActiveTime,
		CreatedAt:      sess.CreatedAt,
	}
}

func SessionListToResponse(list *models.SessionList) *SessionListResponse {
	if list == nil {
		return nil
	}

	sessions := make([]*SessionResponse, 0, len(list.Sessions))
	for _, s := range list.Sessions {
		sessions = append(sessions, SessionToResponse(s))
	}

	return &SessionListResponse{
		TotalCount: list.TotalCount,
		Sessions:   sessions,
	}
}
