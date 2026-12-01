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

	"root-cms/internal/auth"
	"root-cms/internal/render"
	"root-cms/internal/shared/cache"
	"root-cms/internal/shared/config"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/migrate"
	"root-cms/internal/site"
	"root-cms/internal/user"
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

	// Schema owner: only this step may use it, the runtime pool never does.
	if err := migrate.Run(startCtx, cfg.Database.MigrationDSN()); err != nil {
		return err
	}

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

	authService, err := auth.NewService(
		user.NewRepository(pool),
		auth.NewSessionStore(pool),
		cacheClient,
		auth.Config{},
	)
	if err != nil {
		return fmt.Errorf("wiring auth: %w", err)
	}

	created, err := authService.Bootstrap(startCtx, cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		return fmt.Errorf("bootstrapping first admin: %w", err)
	}
	if created {
		logger.Info("bootstrapped the first admin", "email", cfg.AdminEmail)
	}

	router := newRouter(cfg, logger, pool, cacheClient, authService)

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

func newRouter(
	cfg config.Config,
	logger *slog.Logger,
	db render.Pinger,
	redis render.Pinger,
	authService *auth.Service,
) *gin.Engine {
	if cfg.BuildEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery(), requestLogger(logger))

	// The API is reachable only through Caddy on the internal network; trusting
	// its X-Forwarded-For keeps rate limits per client instead of per proxy.
	_ = router.SetTrustedProxies([]string{"0.0.0.0/0", "::/0"})
	// Strict handlers receive *gin.Context as context.Context; without this
	// fallback Value() would not see the request context set by middleware.
	router.ContextWithFallback = true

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

	auth.Register(router, authService, logger)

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
