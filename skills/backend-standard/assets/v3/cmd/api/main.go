// Package main is the executable entrypoint at cmd/api/main.go. It is a thin composition root:
// it wires config, logging, database, middleware, and routes into a Fiber app and starts the
// server — no business logic lives here.
// Replace {module} import paths with your actual Go module path (imports are module-rooted, so
// they are unaffected by this file living under cmd/api).
// Fiber v3: handlers take fiber.Ctx (an interface), not *fiber.Ctx.
// A new module sets its go line as backend-standard "Go version" says. Fiber v3 requires Go 1.26 or newer.
package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	fiberutils "github.com/gofiber/utils/v2"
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

	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ErrorHandler: utils.ErrorHandler, // the one error body for typed errors and framework errors
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	})

	// Middleware order: request id and request logging outermost so every request gets its one
	// line (a panic unwinds through an inner logger without one), then recovery.
	app.Use(requestid.New(requestid.Config{Generator: fiberutils.UUIDv4})) // the contract wants a UUID; v3's default is not one
	app.Use(middleware.RequestLogger(logger))
	app.Use(middleware.Recover())
	app.Use(helmet.New())                                                                 // security headers; free
	app.Use(cors.New(cors.Config{AllowOrigins: strings.Split(cfg.CORSAllowOrigins, ",")})) // the SPA's origin(s)

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Protected API group. Swap middleware.Auth for real verification.
	api := app.Group("/api/v1", middleware.Auth())
	// Auth health check, and the first request line of a new project; keep it.
	api.Get("/ping", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	validate := utils.NewValidator()
	_, _ = api, validate // mount routes here from internal/routes.go, e.g. routes.Register(api, db, logger, validate)

	// SIGINT/SIGTERM stop the server gracefully: Listen returns once in-flight requests finish or
	// HTTPShutdownTimeout passes, and the deferred db.Close and logger.Sync then run.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("server starting", zap.String("addr", cfg.ServerAddr))
	err = app.Listen(cfg.ServerAddr, fiber.ListenConfig{
		DisableStartupMessage: true, // the banner is an unstructured line on stdout
		GracefulContext:       ctx,
		ShutdownTimeout:       cfg.HTTPShutdownTimeout,
	})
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
