package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/pkg/platform/httpx/middleware"
)

// NewRouter builds the HTTP engine with tracing, access logs, CORS, and compression.
// It registers the health ping, email-code submission, registration, password and session
// login, token-exchange, token-refresh, and JWKS routes without starting a listener.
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

	tokenApi := authApi.Group("/token")
	tokenApi.POST("/exchange", di.Auth.ExchangeAuthCode)
	tokenApi.POST("/refresh", di.Auth.RefreshAccessToken)
	tokenApi.GET("/jwks", di.Auth.JWKS)

	return r
}
