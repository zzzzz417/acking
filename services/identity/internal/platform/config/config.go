package config

import (
	"time"

	"github.com/zzzz417/acking/services/pkg/platform/databasex"
	"github.com/zzzz417/acking/services/pkg/platform/logx"
	"github.com/zzzz417/acking/services/pkg/platform/redisx"
)

// NewConfig creates an empty configuration tree for environment parsing.
func NewConfig() *Config {
	return new(Config)
}

// Config contains all runtime configuration for the identity service.
// Environment parsing allocates its nested sections and applies envDefault values;
// direct struct construction does not populate those defaults.
type Config struct {
	// Server configures the public HTTP server.
	Server *Server `env:",init" envPrefix:"SERVER_"`
	// Token configures access-token signing.
	Token *Token `env:",init" envPrefix:"TOKEN_"`
	// Email configures SMTP delivery and the asynchronous email worker.
	Email *Email `env:",init" envPrefix:"EMAIL_"`
	// Redis configures the shared Redis connection.
	Redis *redisx.Config `env:",init" envPrefix:"REDIS_"`
	// Database configures the MySQL connection and SQL connection pool.
	Database *databasex.Config `env:",init" envPrefix:"DATABASE_"`
	// Log configures structured application logging.
	Log *logx.Config `env:",init" envPrefix:"LOG_"`
}

// Server contains HTTP server and cross-origin request settings.
type Server struct {
	// Port is the TCP port exposed by the HTTP server.
	Port int `env:"PORT,required" validate:"required,gte=1,lte=65535"`

	// ShutdownTimeout limits graceful HTTP server shutdown.
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s" validate:"gt=0"`
	// ReadTimeout limits how long the server spends reading an entire request.
	ReadTimeout time.Duration `env:"READ_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	// WriteTimeout limits how long the server spends writing a response.
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	// IdleTimeout limits how long an idle keep-alive connection remains open.
	IdleTimeout time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s" validate:"required,gt=0"`
	// ReadHeaderTimeout limits how long the server spends reading request headers.
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	// AllowedOrigins lists the origins accepted by the CORS middleware.
	AllowedOrigins []string `env:"ALLOWED_ORIGINS" envDefault:"" validate:"required,dive,url|oneof=*"`
	// AllowedMethods lists the HTTP methods accepted by the CORS middleware.
	AllowedMethods []string `env:"ALLOWED_METHODS" envDefault:"*" validate:"required,dive,oneof=* GET POST PUT PATCH DELETE HEAD OPTIONS CONNECT"`
	// RunMode selects the Gin runtime mode.
	RunMode string `env:"RUN_MODE" envDefault:"debug" validate:"required,oneof=debug release"`
	// SessionTimeout is the positive lifetime of the login session record and its cookie.
	// Login also uses it as a lower bound for the tokens-version record TTL.
	SessionTimeout time.Duration `env:"SESSION_TIMEOUT" envDefault:"604800s" validate:"required,gt=0"`
	// SessionCookieName is the name of the cookie that carries the login session.
	SessionCookieName string `env:"SESSION_COOKIE_NAME" envDefault:"identity_session" validate:"required"`
	// SessionCookieDomain is the session cookie Domain attribute; empty limits the cookie to the response host.
	SessionCookieDomain string `env:"SESSION_COOKIE_DOMAIN"`
	// SessionCookiePath is the session cookie Path attribute.
	SessionCookiePath string `env:"SESSION_COOKIE_PATH" envDefault:"/" validate:"required"`
	// SessionCookieSecure sets the Secure attribute so browsers send the cookie only over HTTPS.
	// Disable it only for local HTTP testing.
	SessionCookieSecure bool `env:"SESSION_COOKIE_SECURE" envDefault:"true"`
	// AuthCodeTimeout is the positive lifetime of a one-time authorization code.
	AuthCodeTimeout time.Duration `env:"AUTH_CODE_TIMEOUT" envDefault:"15s" validate:"required,gt=0"`
	// VerifyCodeExpiration is the positive TTL applied when a verification record is created.
	VerifyCodeExpiration time.Duration `env:"VERIFY_CODE_EXPIRATION" envDefault:"5m" validate:"required,gt=0"`

	// VerifyCodeSize is the positive number of decimal digits generated for an email code.
	VerifyCodeSize uint `env:"VERIFY_CODE_SIZE" envDefault:"6" validate:"required,gte=1"`

	// SnowflakeGeneratorID selects the generator node; configuration requires a positive value.
	// Generator construction also rejects values above 1023. Concurrent instances need distinct IDs.
	SnowflakeGeneratorID int64 `env:"SNOWFLAKE_GENERATOR_ID" envDefault:"1" validate:"required,gte=1"`
}

// Token contains access-token signing settings.
type Token struct {
	// Issuer is the JWT iss claim written into every access token.
	Issuer string `env:"ISSUER" validate:"required"`
	// PrivateKeyFile is the path of the PEM-encoded RSA private key (PKCS #1 or PKCS #8)
	// used to sign RS256 access tokens. The file must exist when configuration is validated.
	PrivateKeyFile string `env:"PRIVATE_KEY_FILE" validate:"required,file"`
}

// Email contains SMTP connection, sender identity, and background-task settings.
type Email struct {
	// SMTPPort is the SMTP server TCP port.
	SMTPPort int `env:"SMTP_PORT" validate:"required,gte=1,lte=65535"`
	// SMTPHost is the SMTP server hostname used for dialing and TLS verification.
	SMTPHost string `env:"SMTP_HOST" validate:"required,hostname"`
	// SMTPUserName is the username used for SMTP authentication.
	SMTPUserName string `env:"SMTP_USER" validate:"required"`
	// SMTPUserPass is the password or application token used for SMTP authentication.
	SMTPUserPass string `env:"SMTP_USER_PASS" validate:"required"`
	// Timeout limits SMTP connection and protocol operations.
	Timeout time.Duration `env:"TIMEOUT" envDefault:"5s" validate:"gt=0"`
	// HELO is the hostname announced in the SMTP HELO/EHLO command.
	HELO string `env:"HELO" validate:"required,hostname"`
	// FromName is the display name shown in the message's From header.
	FromName string `env:"FROM_NAME" validate:"required"`
	// FromAddress is the sender address used in the message's From header.
	FromAddress string `env:"FROM_ADDRESS" validate:"required,email"`
	// ReplyToAddress is the address recipients should use when replying to a message.
	ReplyToAddress string `env:"REPLY_TO_ADDRESS" validate:"required,email"`

	// MaxRetryCount is the maximum number of retries after the initial delivery attempt.
	MaxRetryCount int `env:"MAX_RETRY_COUNT" envDefault:"3" validate:"gte=0"`
	// TaskTimeout limits how long one email delivery task attempt may run.
	TaskTimeout time.Duration `env:"TASK_TIMEOUT" envDefault:"40s" validate:"gt=0"`
	// WorkerShutdownTimeout limits how long shutdown waits for active email tasks to finish.
	WorkerShutdownTimeout time.Duration `env:"WORKER_SHUTDOWN_TIMEOUT" envDefault:"1m" validate:"gt=0"`
	// WorkerConcurrency limits the number of email tasks processed concurrently by this worker.
	WorkerConcurrency int `env:"WORKER_CONCURRENCY" envDefault:"10" validate:"gt=0"`
}
