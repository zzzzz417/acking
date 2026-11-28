package middleware

import (
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
)

// Trace copies the request ID into the standard request context.
// Register it after the request ID middleware.
func Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := requestid.Get(c)

		ctx := tracex.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
