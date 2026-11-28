package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"go.uber.org/zap"
)

// AccessLog records the status and duration of each HTTP request.
// logger must be non-nil and remains owned by the caller.
// Register AccessLog after request ID middleware and before recovery middleware.
func AccessLog(l *zap.Logger) gin.HandlerFunc {
	l = l.Named("http.access")
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		statusCode := c.Writer.Status()
		fields := []zap.Field{
			zap.String("trace_id", tracex.TraceID(c.Request.Context())),
			zap.String("path", path),
			zap.String("method", method),
			zap.String("client_ip", c.ClientIP()),
			zap.String("route", c.FullPath()),
			zap.Int("status_code", statusCode),
			zap.Duration("latency", time.Since(start)),
		}

		switch {
		case statusCode >= http.StatusInternalServerError:
			l.Error("access log", fields...)
		case statusCode >= http.StatusBadRequest:
			l.Warn("access log", fields...)
		default:
			l.Info("access log", fields...)
		}
	}
}
