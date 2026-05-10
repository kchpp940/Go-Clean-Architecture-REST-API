package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/internal/models"
)

func TestRoutes_SessionRoutesOrder(t *testing.T) {
	t.Parallel()

	t.Run("all_others_route_should_not_be_treated_as_session_id", func(t *testing.T) {
		revokeAllOtherCalled := false
		revokeSessionCalled := false

		e := echo.New()

		e.DELETE("/sessions/all/others", func(c echo.Context) error {
			revokeAllOtherCalled = true
			return c.NoContent(http.StatusOK)
		})

		e.DELETE("/sessions/:session_id", func(c echo.Context) error {
			revokeSessionCalled = true
			return c.NoContent(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodDelete, "/sessions/all/others", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		require.True(t, revokeAllOtherCalled, "all/others route should be called")
		require.False(t, revokeSessionCalled, ":session_id route should NOT be called for all/others")
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("actual_uuid_should_be_treated_as_session_id", func(t *testing.T) {
		revokeAllOtherCalled := false
		revokeSessionCalled := false
		revokedSessionID := ""

		e := echo.New()

		e.DELETE("/sessions/all/others", func(c echo.Context) error {
			revokeAllOtherCalled = true
			return c.NoContent(http.StatusOK)
		})

		e.DELETE("/sessions/:session_id", func(c echo.Context) error {
			revokeSessionCalled = true
			revokedSessionID = c.Param("session_id")
			return c.NoContent(http.StatusOK)
		})

		sessionID := uuid.New().String()
		req := httptest.NewRequest(http.MethodDelete, "/sessions/"+sessionID, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		require.False(t, revokeAllOtherCalled, "all/others route should NOT be called for UUID")
		require.True(t, revokeSessionCalled, ":session_id route should be called for UUID")
		require.Equal(t, sessionID, revokedSessionID)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("routes_registration_order_with_wildcard_first_still_works", func(t *testing.T) {
		revokeAllOtherCalled := false
		revokeSessionCalled := false

		e := echo.New()

		e.DELETE("/sessions/:session_id", func(c echo.Context) error {
			revokeSessionCalled = true
			return c.NoContent(http.StatusOK)
		})

		e.DELETE("/sessions/all/others", func(c echo.Context) error {
			revokeAllOtherCalled = true
			return c.NoContent(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodDelete, "/sessions/all/others", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		require.True(t, revokeAllOtherCalled, "all/others route should be called even when registered after :session_id")
		require.False(t, revokeSessionCalled, ":session_id route should NOT be called for all/others")
		require.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestAuthRoutes_SessionDeviceFields(t *testing.T) {
	t.Parallel()

	t.Run("session_model_should_have_device_fields", func(t *testing.T) {
		sess := &models.Session{
			SessionID:  "test-session-id",
			DeviceName: "iPhone 15 Pro",
			IPAddress:  "192.168.1.100",
			UserAgent:  "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)",
		}

		require.Equal(t, "test-session-id", sess.SessionID)
		require.Equal(t, "iPhone 15 Pro", sess.DeviceName)
		require.Equal(t, "192.168.1.100", sess.IPAddress)
		require.Equal(t, "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)", sess.UserAgent)
	})
}
