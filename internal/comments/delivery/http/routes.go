package http

import (
	"github.com/labstack/echo/v4"

	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/middleware"
)

// Map comments routes
func MapCommentsRoutes(commGroup *echo.Group, h comments.Handlers, mw *middleware.MiddlewareManager) {
	commGroup.POST("", h.Create(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.DELETE("/:comment_id", h.Delete(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.PUT("/:comment_id", h.Update(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.GET("/:comment_id", h.GetByID())
	commGroup.GET("/byNewsId/:news_id", h.GetAllByNewsID())

	// Admin only routes for comment moderation
	commGroup.POST("/:comment_id/approve", h.Approve(), mw.AuthSessionMiddleware, mw.AdminMiddleware, mw.CSRF)
	commGroup.POST("/:comment_id/reject", h.Reject(), mw.AuthSessionMiddleware, mw.AdminMiddleware, mw.CSRF)

	// User can view their own comments (uses current logged-in user, no URL parameter)
	commGroup.GET("/mine", h.GetByAuthorID(), mw.AuthSessionMiddleware)
}
