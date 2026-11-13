package app

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/catalog"
	"github.com/xD1111111/Gradewave/internal/config"
	"github.com/xD1111111/Gradewave/internal/middleware"
	"github.com/xD1111111/Gradewave/internal/store"
	"github.com/xD1111111/Gradewave/internal/validator"
)

type App struct {
	fiber *fiber.App
	db    *pgxpool.Pool
}

func NewApp(ctx context.Context, cfg config.Config, log *slog.Logger) (*App, error) {
	tokens, err := auth.ParseTokens(cfg.AuthTokens)
	if err != nil {
		return nil, fmt.Errorf("loading auth tokens: %w", err)
	}
	startup, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	db, err := store.Open(startup, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	if err := store.Migrate(startup, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrating database: %w", err)
	}
	return newApp(db, tokens, log), nil
}

func newApp(db *pgxpool.Pool, tokens auth.Tokens, log *slog.Logger) *App {
	server := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewCustomErrorHandler(log),
		JSONDecoder: func(body []byte, dst any) error {
			if jsontext.Value(body).Kind() != '{' {
				return errors.New("expected a JSON object")
			}
			return json.Unmarshal(body, dst, json.RejectUnknownMembers(true))
		},
		StructValidator: validator.NewCustomValidator(),
		CaseSensitive:   true,
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    15 * time.Second,
		IdleTimeout:     60 * time.Second,
	})
	server.Hooks().OnListen(func(data fiber.ListenData) error {
		log.Info("server is starting", "host", data.Host, "port", data.Port, "tls", data.TLS)
		return nil
	})
	server.Use(recover.New())
	server.Use(func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	})
	app := new(App{fiber: server, db: db})
	registerRoutes(server, app.Health, catalog.NewHandler(catalog.NewSqlcRepository(db)), tokens)
	return app
}

func (a *App) Start(ctx context.Context, cfg config.Config) error {
	if err := a.fiber.Listen(cfg.HTTPAddress, fiber.ListenConfig{
		GracefulContext:       ctx,
		ShutdownTimeout:       cfg.GracefulTimeout,
		DisableStartupMessage: true,
	}); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("starting fiber app: %w", err)
	}
	return nil
}

func (a *App) Close() {
	a.db.Close()
}
