package session

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

const (
	sessionPrefix    = "api-session"
	userSessionsKey  = "user-sessions"
	sessionKeyFormat = "%s: %s"
)

// SessionID 是会话的唯一标识符（UUID字符串）
type SessionID string

// SessionKey 是 Redis 中存储会话的完整键名
type SessionKey string

// UserSessionsKey 是 Redis 中存储用户所有会话列表的键名
type UserSessionsKey string

// NewSessionKey 从 SessionID 创建 SessionKey
func NewSessionKey(sessionID SessionID) SessionKey {
	return SessionKey(fmt.Sprintf(sessionKeyFormat, sessionPrefix, sessionID))
}

// NewUserSessionsKey 从用户ID字符串创建 UserSessionsKey
func NewUserSessionsKey(userIDStr string) UserSessionsKey {
	return UserSessionsKey(fmt.Sprintf(sessionKeyFormat, userSessionsKey, userIDStr))
}

// SessionIDFromKey 从 SessionKey 提取 SessionID
func SessionIDFromKey(key SessionKey) (SessionID, error) {
	keyStr := string(key)
	if !strings.HasPrefix(keyStr, sessionPrefix) {
		return "", errors.Errorf("invalid session key: missing prefix %s", sessionPrefix)
	}

	// 跳过前缀和 ": "
	parts := strings.SplitN(keyStr, ": ", 2)
	if len(parts) != 2 {
		return "", errors.Errorf("invalid session key format: %s", keyStr)
	}

	return SessionID(parts[1]), nil
}

// String 返回 SessionID 的字符串表示
func (s SessionID) String() string {
	return string(s)
}

// String 返回 SessionKey 的字符串表示
func (k SessionKey) String() string {
	return string(k)
}

// String 返回 UserSessionsKey 的字符串表示
func (k UserSessionsKey) String() string {
	return string(k)
}

// IsValidSessionKey 验证是否为有效的 SessionKey
func IsValidSessionKey(key string) bool {
	return strings.HasPrefix(key, sessionPrefix)
}

// ExtractSessionIDFromCookieValue 从 cookie value 中提取 SessionID
// 注意：当前实现中 cookie value 就是完整的 SessionKey
func ExtractSessionIDFromCookieValue(cookieValue string) (SessionID, error) {
	if !IsValidSessionKey(cookieValue) {
		return "", errors.Errorf("invalid cookie value: not a valid session key")
	}
	return SessionIDFromKey(SessionKey(cookieValue))
}

// CookieValueFromSessionID 从 SessionID 创建 cookie value
// 注意：当前实现中 cookie value 就是完整的 SessionKey
func CookieValueFromSessionID(sessionID SessionID) string {
	return NewSessionKey(sessionID).String()
}
