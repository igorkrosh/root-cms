// Command api is the HTTP server: public rendering, the admin API and the
// agent API. It is the composition root: config, dependencies and routes are
// wired here and nowhere else.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"root-cms/internal/render"
	"root-cms/internal/shared/cache"
	"root-cms/internal/shared/config"
	"root-cms/internal/shared/database"
	"root-cms/internal/site"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	pool, err := database.Open(startCtx, cfg.Database.DSN())
	if err != nil {
		return err
	}
	defer pool.Close()

	cacheClient, err := cache.Open(startCtx, cfg.RedisAddr)
	if err != nil {
		return err
	}
	defer cacheClient.Close()

	router := newRouter(cfg, logger, pool, cacheClient)

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.APIPort),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()

	logger.Info("api listening", "addr", srv.Addr, "build_env", cfg.BuildEnv)

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving http: %w", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutting down: %w", err)
		}
	}

	return nil
}

func newRouter(cfg config.Config, logger *slog.Logger, db render.Pinger, redis render.Pinger) *gin.Engine {
	if cfg.BuildEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery(), requestLogger(logger))

	// Liveness: no dependency of the API is involved.
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	tlsPermission := site.NewTLSPermission(cfg.InternalAPISecret, cfg.BuildEnv)
	router.GET("/api/internal/tls/allow", func(c *gin.Context) {
		domain := c.Query("domain")
		err := tlsPermission.Allow(c.Query("secret"), domain)
		logger.Info("tls permission", "host", domain, "allowed", err == nil)

		switch {
		case err == nil:
			c.String(http.StatusOK, "ok")
		case errors.Is(err, site.ErrInvalidHost):
			c.String(http.StatusBadRequest, "invalid domain")
		default:
			c.String(http.StatusForbidden, "denied")
		}
	})

	page := render.Placeholder{Database: db, Cache: redis}
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "no such endpoint"})
			return
		}
		// Gin marks unmatched requests as 404; the public page is a valid response.
		c.Status(http.StatusOK)
		page.ServeHTTP(c.Writer, c.Request)
	})

	return router
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"method", c.Request.Method,
			"host", c.Request.Host,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}
