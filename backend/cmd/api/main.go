package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"

	"github.com/abidalfrz/math-handwritten/internal/cache"
	"github.com/abidalfrz/math-handwritten/internal/client"
	"github.com/abidalfrz/math-handwritten/internal/config"
	"github.com/abidalfrz/math-handwritten/internal/domain"
	"github.com/abidalfrz/math-handwritten/internal/handler"
	"github.com/abidalfrz/math-handwritten/internal/middleware"
	"github.com/abidalfrz/math-handwritten/internal/repository"
	"github.com/abidalfrz/math-handwritten/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to open database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := db.PingContext(pingCtx); err != nil {
		slog.Error("failed to ping database", "err", err)
		os.Exit(1)
	}

	var predCache domain.PredictionCache
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	redisPingCtx, cancelRedisPing := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelRedisPing()
	if err := rdb.Ping(redisPingCtx).Err(); err != nil {
		slog.Warn("redis unavailable, running without cache", "addr", cfg.RedisAddr, "err", err)
		_ = rdb.Close()
	} else {
		slog.Info("redis connected", "addr", cfg.RedisAddr)
		defer rdb.Close()
		predCache = cache.NewPredictionCache(rdb)
	}

	aiClient := client.NewAIClient(cfg.AIServiceURL, time.Duration(15)*time.Second)
	predRepo := repository.NewPredictionRepository(db)
	predSvc := service.NewPredictionService(predRepo, aiClient, predCache)
	predHandler := handler.NewPredictionHandler(predSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /api/predict", predHandler.Predict)
	mux.HandleFunc("GET /api/predictions", predHandler.List)
	mux.HandleFunc("GET /api/predictions/{id}", predHandler.GetByID)

	corsMW := middleware.CORS("http://localhost:3000")
	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      middleware.Logging(corsMW(mux)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("go backend started", "port", cfg.AppPort, "ai_url", cfg.AIServiceURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced shutdown", "err", err)
	}
	slog.Info("server stopped cleanly")
}
