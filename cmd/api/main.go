// cmd/api/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go_blog/internal/cache"
	"go_blog/internal/config"
	"go_blog/internal/db"
	httpserver "go_blog/internal/http"
	"go_blog/internal/logger"
	"go_blog/internal/search"

	"go.uber.org/zap"
)

func main() {
	// Config & Logger
	cfg := config.Load()
	logg := logger.New(cfg.AppEnv)
	defer logg.Sync()

	logg.Info("starting go-blog api",
		zap.String("env", cfg.AppEnv),
		zap.String("port", cfg.AppPort))

	// Postgres
	gormDB, err := db.Connect(cfg.DatabaseURL, logg)
	if err != nil {
		logg.Fatal("db connect failed", zap.Error(err))
	}
	if err := db.Ping(gormDB); err != nil {
		logg.Fatal("db ping failed", zap.Error(err))
	}

	// Redis
	redisCli, err := cache.New(cfg, logg)
	if err != nil {
		logg.Fatal("redis connect failed", zap.Error(err))
	}
	defer redisCli.Close()

	// Elasticsearch
	esCli, err := search.New(cfg, logg)
	if err != nil {
		logg.Fatal("es connect failed", zap.Error(err))
	}
	// ensure index exists
	if err := search.EnsureIndex(context.Background(), esCli, cfg.ESIndex, logg); err != nil {
		logg.Fatal("ensure es index failed", zap.Error(err))
	}

	// HTTP server
	router := httpserver.NewRouter(cfg, logg, gormDB, redisCli, esCli)

	srv := &http.Server{
		Addr:           ":" + cfg.AppPort,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logg.Fatal("server error", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	logg.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v\n", err)
	}
}
