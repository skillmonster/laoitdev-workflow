// Package main is the executable entrypoint at cmd/api/main.go. It is a thin composition root:
// it wires config, logging, database, middleware, and routes into an Echo app and starts the
// server — no business logic lives here.
// Replace {module} import paths with your actual Go module path (imports are module-rooted, so
// they are unaffected by this file living under cmd/api).
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"{module}/internal/config"
	"{module}/internal/database"
	"{module}/internal/middleware"
	"{module}/internal/utils"
)

func main() {
	// Config from environment (with defaults).
	cfg := config.Load()

	// One logger, injected everywhere. Never use a package-global logger.
	logger, err := newLogger(cfg)
	if err != nil {
		log.Fatalf("init logger: %v", err) // the only unstructured line: the logger does not exist yet
	}
	defer logger.Sync()

	// Database pool. Ping happens inside Connect.
	db, err := database.Connect(cfg)
	if err != nil {
		logger.Fatal("database connect failed", zap.String("event", "db.connect"), utils.ErrField(err))
	}
	defer db.Close()

	app := echo.New()
	app.HTTPErrorHandler = utils.ErrorHandler // the one error body for typed errors and framework errors
	// Behind a reverse proxy set app.IPExtractor (references/echo-v5.md): c.RealIP() is the direct peer.

	// Middleware order: request id and request logging outermost so every request gets its one
	// line (a panic unwinds through an inner logger without one), then recovery.
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(logger))
	app.Use(middleware.Recover())
	app.Use(echomw.Secure())                                          // security headers; free
	app.Use(echomw.CORS(strings.Split(cfg.CORSAllowOrigins, ",")...)) // the SPA's origin(s)
	app.Use(echomw.BodyLimit(int64(cfg.HTTPBodyLimit)))               // Echo has no limit of its own

	app.GET("/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{"status": "ok"})
	})

	// Protected API group. Swap middleware.Auth for real verification.
	api := app.Group("/api/v1", middleware.Auth())
	// Auth health check, and the first request line of a new project; keep it.
	api.GET("/ping", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{"status": "ok"})
	})
	validate := utils.NewValidator()
	_, _ = api, validate // mount routes here from internal/routes.go, e.g. routes.Register(api, db, logger, validate)

	// SIGINT/SIGTERM stop the server gracefully: Start returns once in-flight requests finish or
	// HTTPShutdownTimeout passes, and the deferred db.Close and logger.Sync then run.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("server starting", zap.String("addr", cfg.ServerAddr))
	err = echo.StartConfig{
		Address:         cfg.ServerAddr,
		HideBanner:      true, // the banner and port are unstructured lines on stdout
		HidePort:        true,
		GracefulTimeout: cfg.HTTPShutdownTimeout,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadTimeout, s.WriteTimeout, s.IdleTimeout = cfg.HTTPReadTimeout, cfg.HTTPWriteTimeout, cfg.HTTPIdleTimeout
			return nil
		},
		OnShutdownError: func(err error) {
			logger.Error("shutdown incomplete", zap.String("event", "server.shutdown"), utils.ErrField(err))
		},
	}.Start(ctx, app)
	if err != nil {
		logger.Error("server stopped", zap.String("event", "server.run"), utils.ErrField(err)) // not Fatal: os.Exit would skip the defers
		return
	}
	logger.Info("server stopped")
}

// newLogger builds the zap logger to the structured-logging contract: one JSON line per event on
// stdout, keys time/level/message, UTC milliseconds, service and env on every line, no caller and
// no stack trace (context fields replace them). LOG_LEVEL overrides the level; local gets the
// console encoder.
func newLogger(cfg *config.Config) (*zap.Logger, error) {
	zc := zap.NewProductionConfig()
	if err := zc.Level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return nil, fmt.Errorf("LOG_LEVEL %q: %w", cfg.LogLevel, err)
	}
	zc.Sampling = nil
	zc.OutputPaths = []string{"stdout"}
	zc.ErrorOutputPaths = []string{"stdout"}
	zc.DisableCaller = true
	zc.DisableStacktrace = true
	zc.EncoderConfig.TimeKey = "time"
	zc.EncoderConfig.MessageKey = "message"
	zc.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000Z"))
	}
	if cfg.Env == "local" {
		zc.Encoding = "console"
	}
	return zc.Build(zap.Fields(zap.String("service", cfg.AppName), zap.String("env", cfg.Env)))
}
