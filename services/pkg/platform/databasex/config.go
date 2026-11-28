package databasex

import "time"

// Config contains MySQL connection and SQL connection-pool settings.
type Config struct {
	// Host is the MySQL server hostname or IP address without a port.
	Host string `env:"HOST,required" validate:"required"`
	// Port is the MySQL TCP port.
	Port int `env:"PORT" validate:"gte=1,lte=65535"`
	// Username is the account used to authenticate with MySQL.
	Username string `env:"USERNAME,required" validate:"required"`
	// Password is the password used to authenticate with MySQL.
	Password string `env:"PASSWORD,required" validate:"required"`
	// DBName is the application database selected after connecting.
	DBName string `env:"DB,required" validate:"required"`

	// TLS enables verified TLS for the MySQL connection.
	TLS bool `env:"TLS" envDefault:"false"`
	// TimePlace is the IANA time-zone name used when decoding MySQL time values.
	TimePlace string `env:"TIME_PLACE" envDefault:"Asia/Shanghai" validate:"required"`
	// DialTimeout limits how long establishing a MySQL connection may take.
	DialTimeout time.Duration `env:"DIAL_TIMEOUT" envDefault:"5s" validate:"gt=0"`
	// ReadTimeout limits socket reads for MySQL operations.
	ReadTimeout time.Duration `env:"READ_TIMEOUT" envDefault:"5s" validate:"gt=0"`
	// WriteTimeout limits socket writes for MySQL operations.
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"5s" validate:"gt=0"`
	// MaxOpenConns is the maximum number of open database connections.
	MaxOpenConns int `env:"MAX_OPEN_CONN" envDefault:"20" validate:"gte=1"`
	// MaxIdleConns is the maximum number of idle connections retained in the pool.
	MaxIdleConns int `env:"MAX_IDLE_CONN" envDefault:"10" validate:"gte=0,ltefield=MaxOpenConns"`
	// MaxLifetime is the maximum time a connection may be reused.
	MaxLifetime time.Duration `env:"MAX_LIFETIME" envDefault:"30m" validate:"gt=0"`
	// MaxIdleTime is the maximum time a connection may remain idle.
	MaxIdleTime time.Duration `env:"MAX_IDLE_TIME" envDefault:"5m" validate:"gt=0"`
}
