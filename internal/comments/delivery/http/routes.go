package http

import (
	"github.com/labstack/echo/v4"

	"github.com/AleksK1NG/api-mc/internal/comments"
	"github.com/AleksK1NG/api-mc/internal/middleware"
)

func MapCommentsRoutes(commGroup *echo.Group, h comments.Handlers, mw *middleware.MiddlewareManager) {
	commGroup.POST("", h.Create(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.DELETE("/:comment_id", h.Delete(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.PUT("/:comment_id", h.Update(), mw.AuthSessionMiddleware, mw.CSRF)
	commGroup.GET("/:comment_id", h.GetByID())
	commGroup.GET("/byNewsId/:news_id", h.GetPublicByNewsID())
	commGroup.GET("/mine", h.GetMine(), mw.AuthSessionMiddleware)
	commGroup.GET("/admin", h.GetAllForAdmin(), mw.AuthSessionMiddleware, mw.AdminMiddleware)
	commGroup.PUT("/:comment_id/status", h.UpdateStatus(), mw.AuthSessionMiddleware, mw.AdminMiddleware)
}
