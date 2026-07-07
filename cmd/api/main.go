package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/feliperodrigues05/pyro-backend/config"
	"github.com/feliperodrigues05/pyro-backend/internal/api"
	"github.com/feliperodrigues05/pyro-backend/internal/api/token"
	"github.com/feliperodrigues05/pyro-backend/internal/auth"
	"github.com/feliperodrigues05/pyro-backend/internal/storage"
	"github.com/feliperodrigues05/pyro-backend/internal/users"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lmittmann/tint"
	"github.com/redis/go-redis/v9"
)

func main() {
	bootLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()

	if err != nil {
		bootLogger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		bootLogger.Error("failed to load timezone", "timezone", cfg.Timezone, "error", err)
		os.Exit(1)
	}
	time.Local = loc

	logger := newLogger(cfg)

	db := connectDatabase(cfg.Database, logger)
	defer db.Close()

	redisClient := connectRedis(cfg.Redis, logger)
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("failed to close redis connection", "error", err)
		}
	}()

	userRepo := users.NewDBRepository(db)
	tokenService := *token.NewTokenService(cfg.Authentication.Secret, cfg.Authentication.Expiration)

	r := api.NewRouter(api.Dependencies{
		UserActions: users.NewActions(userRepo),
		UserQueries: users.NewQueries(userRepo),
		AuthQueries: auth.NewQueries(userRepo, &tokenService),
		AuthActions: auth.NewActions(userRepo, &tokenService),

		Config:       cfg,
		TokenService: &tokenService,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	go func() {
		logger.Info("[🚀] Server is up and running", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}

func newLogger(cfg *config.Config) *slog.Logger {
	if cfg.IsLocal() {
		return slog.New(tint.NewHandler(os.Stdout, &tint.Options{
			TimeFormat: time.Kitchen,
		}))
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func connectDatabase(c config.DatabaseConfig, logger *slog.Logger) *pgxpool.Pool {
	db, err := storage.ConnectDB(storage.PostgresConfig{
		DSN:          c.DatabaseURL(),
		MaxOpenConns: c.MaxOpenConns,
		MaxIdleConns: c.MaxIdleConns,
		ConnMaxLife:  c.ConnMaxLife,
	})

	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	logger.Info("[🗄️] Database Connected!")
	return db
}

func connectRedis(c config.RedisConfig, logger *slog.Logger) *redis.Client {
	redisClient, err := storage.ConnectRedis(c.RedisURL())

	if err != nil {
		logger.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}

	logger.Info("[🗄️] Redis Connected!")
	return redisClient
}
