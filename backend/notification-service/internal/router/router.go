package router

import (
	"net/http"

	"notification-service/internal/handlers"
	"notification-service/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func New(handler *handlers.NotificationHandler, secret string, origins []string, log *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.OpenTelemetry())
	r.Use(middleware.CorrelationID())
	r.Use(middleware.TraceID())
	r.Use(middleware.Span())
	r.Use(middleware.RequestLogging(log))
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader(middleware.OriginHeader)
		for _, allowed := range origins {
			if origin == allowed {
				c.Writer.Header().Set(middleware.AccessControlAllowOrigin, origin)
				c.Writer.Header().Set(middleware.AccessControlAllowCredentials, "true")
				c.Writer.Header().Set(middleware.AccessControlAllowHeaders, middleware.ContentTypeHeader+", "+middleware.AuthorizationHeader+", "+middleware.CorrelationIDHeader+", "+middleware.TraceIDHeader+", "+middleware.SpanIDHeader)
				c.Writer.Header().Set(middleware.AccessControlExposeHeaders, middleware.CorrelationIDHeader+", "+middleware.TraceIDHeader+", "+middleware.SpanIDHeader+", "+middleware.ParentSpanIDHeader)
				c.Writer.Header().Set(middleware.AccessControlAllowMethods, "GET, PUT, PATCH, OPTIONS")
				break
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})
	api := r.Group("/api/notifications", middleware.RateLimit(), middleware.CookieAuth(secret))
	api.GET("/preferences", handler.GetPreference)
	api.PUT("/preferences", handler.UpdatePreference)
	api.GET("/history", handler.History)
	api.GET("/in-app", handler.InAppNotifications)
	api.GET("/in-app/history", handler.InAppNotificationHistory)
	api.GET("/in-app/unread-count", handler.UnreadInAppCount)
	api.PATCH("/in-app/:id/read", handler.MarkInAppRead)
	api.PUT("/in-app/read-all", handler.MarkAllInAppRead)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "notification-service"})
	})
	return r
}
