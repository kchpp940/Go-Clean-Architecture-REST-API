package errors

import "fmt"

// 错误消息常量
const (
	ErrBadRequest         = "Bad request"
	ErrEmailAlreadyExists = "User with given email already exists"
	ErrNotFound           = "Not Found"
	ErrUnauthorized       = "Unauthorized"
	ErrForbidden          = "Forbidden"
	ErrWrongCredentials   = "Wrong Credentials"
	ErrInternalServer     = "Internal Server Error"
)

// 业务错误类型 - 不依赖 HTTP 状态码
type BusinessErrorType string

const (
	BusinessErrorTypeBadRequest   BusinessErrorType = "BAD_REQUEST"
	BusinessErrorTypeUnauthorized BusinessErrorType = "UNAUTHORIZED"
	BusinessErrorTypeForbidden    BusinessErrorType = "FORBIDDEN"
	BusinessErrorTypeNotFound     BusinessErrorType = "NOT_FOUND"
	BusinessErrorTypeConflict     BusinessErrorType = "CONFLICT"
	BusinessErrorTypeInternal     BusinessErrorType = "INTERNAL"
)

// 便捷的错误消息访问
var (
	BadRequestMessage       = ErrBadRequest
	EmailAlreadyExistsMessage = ErrEmailAlreadyExists
	NotFoundMessage         = ErrNotFound
	UnauthorizedMessage     = ErrUnauthorized
	ForbiddenMessage        = ErrForbidden
	WrongCredentialsMessage = ErrWrongCredentials
	InternalServerMessage   = ErrInternalServer
)

// 预定义的错误值（与 httpErrors 包兼容，用于错误比较）
var (
	BadRequest       = fmt.Errorf("%s", ErrBadRequest)
	Unauthorized     = fmt.Errorf("%s", ErrUnauthorized)
	Forbidden        = fmt.Errorf("%s", ErrForbidden)
	NotFound         = fmt.Errorf("%s", ErrNotFound)
	WrongCredentials = fmt.Errorf("%s", ErrWrongCredentials)
	InternalServer   = fmt.Errorf("%s", ErrInternalServer)
)

// 业务错误
type BusinessError struct {
	Type    BusinessErrorType
	Message string
	Cause   error
}

func (e *BusinessError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (cause: %v)", e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

func (e *BusinessError) Unwrap() error {
	return e.Cause
}

// 创建业务错误的辅助函数
func NewBadRequest(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeBadRequest,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}

func NewUnauthorized(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeUnauthorized,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}

func NewForbidden(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeForbidden,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}

func NewNotFound(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeNotFound,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}

func NewConflict(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeConflict,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}

func NewInternal(message string, cause ...error) error {
	e := &BusinessError{
		Type:    BusinessErrorTypeInternal,
		Message: message,
	}
	if len(cause) > 0 {
		e.Cause = cause[0]
	}
	return e
}
