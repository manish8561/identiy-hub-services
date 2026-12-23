package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// EnableCORS enables credentialed CORS for allowed origins.
func EnableCORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader(OriginHeader)
		if origin != "" {
			if _, ok := allowed[origin]; ok {
				c.Writer.Header().Set(AccessControlAllowOrigin, origin)
				c.Writer.Header().Set(AccessControlAllowCredentials, "true")
				c.Writer.Header().Set(VaryHeader, OriginHeader)
			}
		}

		c.Writer.Header().Set(AccessControlAllowMethods, "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set(AccessControlAllowHeaders, ContentTypeHeader+", "+AuthorizationHeader+", "+CorrelationIDHeader+", "+TraceIDHeader+", "+SpanIDHeader)
		c.Writer.Header().Set(AccessControlExposeHeaders, CorrelationIDHeader+", "+TraceIDHeader+", "+SpanIDHeader+", "+ParentSpanIDHeader)

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
