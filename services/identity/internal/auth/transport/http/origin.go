package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/platform/httpx"
)

// RequireTrustedOrigin rejects cookie-authenticated state-changing requests that a browser marks
// as cross-site or that carry an Origin outside the configured exact allow-list.
// Safe methods (GET, HEAD, OPTIONS) pass through. The wildcard origin "*" is ignored here, so a
// deployment that only configures "*" must list its real origins before these routes accept
// browser requests that send Origin. Requests without Origin and Sec-Fetch-Site, such as curl,
// pass; they cannot carry a victim's cookie through a browser.
func (h *Handler) RequireTrustedOrigin() gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(h.cfg.AllowedOrigins))
	for _, origin := range h.cfg.AllowedOrigins {
		if origin != "*" {
			allowed[origin] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if c.GetHeader("Sec-Fetch-Site") == "cross-site" {
			h.rejectOrigin(c)
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" {
			if _, ok := allowed[origin]; !ok {
				h.rejectOrigin(c)
				return
			}
		}
		c.Next()
	}
}

// rejectOrigin writes a 403 envelope and aborts the handler chain.
func (h *Handler) rejectOrigin(c *gin.Context) {
	status := http.StatusForbidden
	c.AbortWithStatusJSON(status, httpx.ResponseJson(status, "Untrusted origin", nil))
}
