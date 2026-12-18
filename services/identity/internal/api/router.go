package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/pkg/platform/httpx/middleware"
)

// NewRouter builds the HTTP engine with tracing, access logs, CORS, and compression.
// It registers the health ping, registration, login, self-service session, token, and
// /api/admin/v1 administration routes without starting a listener.
// di, di.Config, di.Logger, and di.Auth must be non-nil and ready for use.
func NewRouter(di *Container) *gin.Engine {
	r := gin.New()
	r.Use(requestid.New())
	r.Use(middleware.Trace())
	r.Use(middleware.AccessLog(di.Logger))
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowMethods:     di.Config.AllowedMethods,
		AllowOrigins:     di.Config.AllowedOrigins,
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowCredentials: true,
	}))
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	api := r.Group("/api")

	healthApi := api.Group("/health")
	healthApi.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	authApi := api.Group("/auth")
	sendCode := authApi.Group("/sendCode")
	sendCode.POST("/email/register", di.Auth.SendRegisterVerifyCode)

	//sendCode.POST("/email/login")
	//sendCode.POST("/email/password")
	//sendCode.POST("/sms/register")

	authApi.POST("/register", di.Auth.Register)
	authApi.POST("/login/password", di.Auth.LoginWithPassword)
	authApi.POST("/login/session", di.Auth.LoginWithSession)

	// Self-service routes authenticated by the session cookie.
	authApi.GET("/me", di.Auth.CurrentUser)
	sessionApi := authApi.Group("", di.Auth.RequireTrustedOrigin())
	sessionApi.POST("/logout", di.Auth.Logout)
	sessionApi.POST("/sessions/revoke-all", di.Auth.RevokeOwnTokens)

	tokenApi := authApi.Group("/token")
	tokenApi.POST("/exchange", di.Auth.ExchangeAuthCode)
	tokenApi.POST("/refresh", di.Auth.RefreshAccessToken)
	tokenApi.GET("/jwks", di.Auth.JWKS)

	// Administration routes authenticated by the session cookie. The service layer re-reads the
	// caller's role from MySQL on every request and enforces the actor/target permission rules.
	adminApi := api.Group("/admin/v1", di.Auth.RequireTrustedOrigin())
	adminUsers := adminApi.Group("/users")
	adminUsers.GET("", di.Auth.ListUsers)
	adminUsers.GET("/:id", di.Auth.GetUser)
	adminUsers.POST("/:id/disable", di.Auth.DisableUser)
	adminUsers.POST("/:id/enable", di.Auth.EnableUser)
	adminUsers.POST("/:id/revoke-sessions", di.Auth.RevokeUserTokens)
	adminUsers.PATCH("/:id/role", di.Auth.SetUserRole)

	adminClients := adminApi.Group("/clients")
	adminClients.GET("", di.Auth.ListClients)
	adminClients.POST("", di.Auth.CreateClient)
	adminClients.PATCH("/:client_id/status", di.Auth.SetClientStatus)
	adminClients.POST("/:client_id/secret/rotate", di.Auth.RotateClientSecret)
	adminClients.POST("/:client_id/redirect-uris", di.Auth.AddRedirectURI)
	adminClients.DELETE("/:client_id/redirect-uris/:uri_id", di.Auth.DeleteRedirectURI)

	return r
}
