package logx

// Config contains structured logging settings.
type Config struct {
	// ServiceName identifies the application in structured log records.
	ServiceName string `env:"SERVICE_NAME" validate:"required"`

	// Level is the minimum enabled log level.
	Level string `env:"LEVEL" envDefault:"info" validate:"oneof=debug info warn error dpanic"`
	// Encoding selects JSON or human-readable console output.
	Encoding string `env:"ENCODING" envDefault:"json" validate:"oneof=json console"`
	// Development enables development-mode behavior such as readable stack traces.
	Development bool `env:"DEVELOPMENT" envDefault:"false"`
}
