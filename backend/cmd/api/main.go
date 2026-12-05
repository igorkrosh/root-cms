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
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"root-cms/internal/auth"
	"root-cms/internal/content"
	"root-cms/internal/page"
	"root-cms/internal/render"
	"root-cms/internal/shared/cache"
	"root-cms/internal/shared/config"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/migrate"
	"root-cms/internal/shared/oapi"
	"root-cms/internal/shared/preview"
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
	if err := migrate.RunRiver(startCtx, cfg.Database.MigrationDSN()); err != nil {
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
	defer func() { _ = cacheClient.Close() }()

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

	riverClient, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return fmt.Errorf("wiring jobs: %w", err)
	}

	siteService := site.NewService(site.NewRepository(pool))
	contentRegistry := content.NewRegistry()
	patternStore := content.NewPatternStore(pool, content.NewRiverInserter(riverClient))
	contentRegistry.UsePatterns(patternStore)
	patternService := content.NewPatternService(
		patternStore,
		siteAccess{sites: siteService},
		contentRegistry,
	)
	pageService := page.NewService(
		page.NewRepository(pool),
		siteAccess{sites: siteService},
		contentRegistry,
	)
	previewSigner := preview.NewSigner(cfg.PreviewSecret, cfg.PreviewTTL)

	router := newRouter(cfg, logger, dependencies{
		auth:           authService,
		sites:          siteService,
		pages:          pageService,
		content:        contentRegistry,
		patterns:       patternStore,
		patternService: patternService,
		preview:        previewSigner,
	})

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

// dependencies are the wired features, passed to the router from run.
type dependencies struct {
	auth           *auth.Service
	sites          *site.Service
	pages          *page.Service
	content        *content.Registry
	patterns       *content.PatternStore
	patternService *content.PatternService
	preview        *preview.Signer
}

// siteAccess adapts the site service to the page feature's access port. The
// page feature cannot import site, so cmd injects the implementation.
type siteAccess struct {
	sites *site.Service
}

// Site reports whether the user may work on the site and returns its host.
func (a siteAccess) Site(
	ctx context.Context,
	siteID, userID uuid.UUID,
	workspace bool,
) (string, bool, error) {
	found, err := a.sites.Get(ctx, site.Viewer{UserID: userID, Workspace: workspace}, siteID)
	switch {
	case errors.Is(err, site.ErrNotFound):
		return "", false, nil
	case err != nil:
		return "", false, err
	}

	return found.Host, true, nil
}

// The *API types exist so the generated contract can be composed from feature
// handlers without two embedded fields named Handler.
type authAPI struct{ *auth.Handler }
type siteAPI struct{ *site.Handler }
type pageAPI struct{ *page.Handler }
type contentAPI struct{ *content.Handler }

type apiHandler struct {
	authAPI
	siteAPI
	pageAPI
	contentAPI
}

var _ oapi.StrictServerInterface = apiHandler{}

// newRouter wires every route. Features never register themselves: the
// generated contract is mounted once, under the session middleware.
func newRouter(cfg config.Config, logger *slog.Logger, deps dependencies) *gin.Engine {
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

	tlsPermission := site.NewTLSPermission(cfg.InternalAPISecret, deps.sites)
	router.GET("/api/internal/tls/allow", func(c *gin.Context) {
		domain := c.Query("domain")
		err := tlsPermission.Allow(c.Request.Context(), c.Query("secret"), domain)

		switch {
		case err == nil:
			logger.Info("tls permission", "host", domain, "allowed", true)
			c.String(http.StatusOK, "ok")
		case errors.Is(err, site.ErrInvalidHost):
			c.String(http.StatusBadRequest, "invalid domain")
		default:
			logger.Info("tls permission", "host", domain, "allowed", false, "error", err)
			c.String(http.StatusForbidden, "denied")
		}
	})

	strict := oapi.NewStrictHandlerWithOptions(
		apiHandler{
			authAPI:    authAPI{Handler: auth.NewHandler(deps.auth)},
			siteAPI:    siteAPI{Handler: site.NewHandler(deps.sites)},
			pageAPI:    pageAPI{Handler: page.NewHandler(deps.pages, deps.preview)},
			contentAPI: contentAPI{Handler: content.NewHandler(deps.content, deps.patternService)},
		},
		nil,
		oapi.StrictGinServerOptions{
			RequestErrorHandlerFunc: func(c *gin.Context, err error) {
				c.AbortWithStatusJSON(http.StatusBadRequest, oapi.Error{
					Code:    "invalid_request",
					Message: err.Error(),
				})
			},
			HandlerErrorFunc: func(c *gin.Context, err error) {
				logger.Error("api request failed", "error", err, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusInternalServerError, oapi.Error{
					Code:    "internal",
					Message: "internal error",
				})
			},
			ResponseErrorHandlerFunc: func(c *gin.Context, err error) {
				logger.Error("api response failed", "error", err, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusInternalServerError, oapi.Error{
					Code:    "internal",
					Message: "internal error",
				})
			},
		},
	)

	// The session middleware runs for every API route; handlers decide what a
	// missing session or permission means.
	oapi.RegisterHandlers(router.Group("", deps.auth.Middleware()), strict)

	public := render.Handler{
		Sites:    deps.sites,
		Pages:    deps.pages,
		Patterns: deps.patterns,
		Preview:  deps.preview,
	}
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "no such endpoint"})
			return
		}
		public.ServeHTTP(c.Writer, c.Request)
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
