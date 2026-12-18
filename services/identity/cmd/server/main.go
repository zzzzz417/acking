package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/zzzz417/acking/services/identity/internal/api"
	authservice "github.com/zzzz417/acking/services/identity/internal/auth/application"
	authemail "github.com/zzzz417/acking/services/identity/internal/auth/infrastructure/email"
	authmysql "github.com/zzzz417/acking/services/identity/internal/auth/infrastructure/mysql"
	authredis "github.com/zzzz417/acking/services/identity/internal/auth/infrastructure/redis"
	authhttp "github.com/zzzz417/acking/services/identity/internal/auth/transport/http"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/identity/internal/platform/emailx"
	"github.com/zzzz417/acking/services/identity/internal/platform/jwtx"
	"github.com/zzzz417/acking/services/pkg/platform/configx"
	"github.com/zzzz417/acking/services/pkg/platform/databasex"
	"github.com/zzzz417/acking/services/pkg/platform/logx"
	"github.com/zzzz417/acking/services/pkg/platform/redisx"
	"github.com/zzzz417/acking/services/pkg/snowflakes"
)

func main() {
	if err := Run(); err != nil {
		log.Printf("%+v", err)
		os.Exit(1)
	}
}

// Run initializes application dependencies, serves HTTP requests, and shuts down gracefully.
// It loads the optional .env file, starts the email worker, and owns the clients it creates.
// SIGINT and SIGTERM trigger HTTP shutdown using the configured timeout, followed by cleanup.
// Database schema changes belong to the separate migration command.
func Run() error {
	log.Println("load config start")
	cfg := config.NewConfig()
	if err := configx.Load(cfg, ".env"); err != nil {
		return fmt.Errorf("load config err: %w", err)
	}
	log.Println("load config done")

	log.Println("create redis client start")
	redisClient, err := redisx.NewClient(cfg.Redis)
	if err != nil {
		return fmt.Errorf("create redis client err: %w", err)
	}
	log.Println("create redis client done")
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("close redis client: %v", err)
		}
	}()

	log.Println("create db client start")
	dbClient, err := databasex.NewClient(cfg.Database)
	if err != nil {
		return fmt.Errorf("create db client err: %w", err)
	}
	log.Println("create db client done")
	defer func() {
		if err := dbClient.Close(); err != nil {
			log.Printf("close db client error: %+v", err)
		}
	}()

	log.Println("create logger start")
	logger, err := logx.NewLogger(cfg.Log)
	if err != nil {
		return fmt.Errorf("create logger err: %w", err)
	}
	log.Println("create logger done")
	defer func() {
		if err := logger.Sync(); err != nil {
			log.Printf("sync logger err: %+v", err)
		}
	}()

	log.Println("create mailer start")
	emailClient, err := emailx.NewMailerWithStartTLS(cfg.Email, redisClient, logger)
	if err != nil {
		return fmt.Errorf("create email client err: %w", err)
	}
	log.Println("create mailer done")
	defer func() {
		if err := emailClient.Close(); err != nil {
			log.Printf("close email client error: %+v", err)
		}
	}()

	idGen, err := snowflakes.New(cfg.Server.SnowflakeGeneratorID)
	if err != nil {
		return fmt.Errorf("create id generator err: %w", err)
	}

	signer, err := jwtx.NewSignerFromFile(cfg.Token.PrivateKeyFile, cfg.Token.Issuer)
	if err != nil {
		return fmt.Errorf("create token signer err: %w", err)
	}

	log.Println("create di container start")
	gin.SetMode(cfg.Server.RunMode)
	authService := authservice.NewService(
		authemail.NewEmailStore(emailClient),
		authredis.NewStore(redisClient, cfg.Redis.ServiceName, cfg.Server.VerifyCodeExpiration),
		authmysql.NewUserRepo(dbClient.GormDB),
		authmysql.NewClientRepo(dbClient.GormDB),
		signer,
		authmysql.NewAuditRepo(dbClient.GormDB),
		cfg.Server,
		idGen,
		logger,
	)
	authHandler := authhttp.NewHandler(authService, signer, cfg.Server, logger)

	di, err := api.NewContainer(
		api.WithLogger(logger),
		api.WithConfig(cfg.Server),
		api.WithAuthHandler(authHandler),
	)
	if err != nil {
		return fmt.Errorf("create container err: %w", err)
	}
	log.Println("create di container done")

	httpServer := http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: api.NewRouter(di),

		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
	}
	signalCtx, stopSignal := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignal()

	serverErrChan := make(chan error, 1)
	go func() {
		var err error
		if err = httpServer.ListenAndServe(); errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serverErrChan <- err
	}()

	select {
	case err := <-serverErrChan:
		if err == nil {
			return nil
		}
		return fmt.Errorf("server err: %w", err)
	case <-signalCtx.Done():
		stopSignal()
		log.Println("shutdown signal received")
	}

	shutdownCtx, ShutdownCancel := context.WithTimeout(
		context.Background(),
		cfg.Server.ShutdownTimeout,
	)
	defer ShutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		_ = httpServer.Close()
		return fmt.Errorf("shutdown http server err: %w", err)
	}
	if err := <-serverErrChan; err != nil {
		return fmt.Errorf("server err: %w", err)
	}

	return nil
}
