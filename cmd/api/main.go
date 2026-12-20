package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/config"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	appmiddleware "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/auth"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/camp"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/liffdev"
	linemodule "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if len(os.Args) == 2 && os.Args[1] == "monitor" {
		runMonitor()
		return
	}
	bootLog := config.NewLogger("production")
	if err := config.LoadDotEnv(); err != nil {
		bootLog.Fatal().Err(err).Msg("environment file load failed")
	}
	cfg, err := config.Load()
	if err != nil {
		bootLog.Fatal().Err(err).Msg("configuration error")
	}
	log := config.NewLogger(cfg.AppEnv)

	pool, err := database.Connect(context.Background(), cfg.DatabaseURL, log)
	if err != nil {
		log.Fatal().Err(err).Msg("database connection failed")
	}

	queries := store.New(pool)
	lineClient := linemodule.NewClient(cfg.LineChannelID, cfg.LineAccessToken)
	var menuSync *linemodule.MenuSync
	if cfg.RichMenus != nil {
		menuSync = &linemodule.MenuSync{Pool: pool, Client: lineClient, Menus: *cfg.RichMenus}
	}
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTDuration)
	cookieManager := session.NewCookieManager(cfg.CookieSecure)

	authService := auth.NewService(queries, lineClient, tokenManager)
	authHandler := auth.NewHandler(authService, cookieManager)

	app := fiber.New(fiber.Config{
		AppName:      "chula-chiangmai-camp-api",
		BodyLimit:    42 << 20,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: response.ErrorHandler,
	})
	app.Use(appmiddleware.RequestID())
	app.Use(appmiddleware.Recovery(log))
	app.Use(appmiddleware.Logging(log))
	headerConfig := helmet.Config{CrossOriginEmbedderPolicy: "unsafe-none"}
	if cfg.CookieSecure {
		headerConfig.HSTSMaxAge = 31536000
	}
	app.Use(helmet.New(headerConfig))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodOptions, fiber.MethodDelete},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "X-Request-ID", "X-Roster-Search"},
		ExposeHeaders:    []string{appmiddleware.RequestIDHeader},
		AllowCredentials: true,
		MaxAge:           600,
	}))
	trustedOrigin := appmiddleware.RequireTrustedOrigin(cfg.CORSAllowedOrigins)

	app.Get("/ready", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
		defer cancel()
		if pool.Ping(ctx) != nil {
			return c.SendStatus(503)
		}
		return c.SendString("ready")
	})
	app.Get("/health", func(c fiber.Ctx) error {
		return response.JSON(c, fiber.StatusOK, fiber.Map{"status": "ok"})
	})
	if cfg.AppEnv == "development" && cfg.LineLIFFID != "" {
		liffDevHandler, err := liffdev.NewHandler(cfg.LineLIFFID)
		if err != nil {
			log.Fatal().Err(err).Msg("LIFF development page initialization failed")
		}
		app.Get("/dev/liff", liffDevHandler.Page)
		log.Info().Str("path", "/dev/liff").Msg("LIFF development page enabled")
	}
	app.Get("/favicon.ico", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	if cfg.LineChannelSecret != "" {
		webhookHandler := linemodule.NewWebhookHandler(cfg.LineChannelSecret, log)
		if menuSync != nil {
			webhookHandler.RefreshMenus = menuSync.Refresh
		}
		app.Post("/line/webhook", webhookHandler.Handle)
	}
	app.Post("/auth/line", trustedOrigin, authHandler.LineLogin)

	authenticated := app.Group("", appmiddleware.Authenticate(tokenManager, appmiddleware.Sessions{DB: pool}))
	authenticated.Use(trustedOrigin)
	authenticated.Post("/auth/logout", authHandler.Logout)

	adminRoutes := authenticated.Group("/admin", appmiddleware.RequireAdmin)
	campAPI := camp.API{Quota: lineClient.Status, Pool: pool, Tokens: tokenManager, Cookies: cookieManager}
	if bucket := os.Getenv("EVIDENCE_BUCKET"); bucket != "" {
		campAPI.Evidence, err = camp.NewS3(context.Background(), bucket, os.Getenv("AWS_REGION"))
		if err != nil {
			log.Fatal().Err(err).Msg("S3 configuration failed")
		}
	}
	campAPI.Register(authenticated, adminRoutes)
	queueCtx, stopQueue := context.WithCancel(context.Background())
	defer stopQueue()
	if menuSync != nil {
		go menuSync.Run(queueCtx, func(err error) { log.Warn().Err(err).Msg("LINE rich menu sync failed") })
	}
	go campAPI.RunRetention(queueCtx, func(err error) { log.Warn().Err(err).Msg("scheduled contact cleanup failed") })
	go campAPI.RunPreviewCleanup(queueCtx, func(err error) {
		log.Warn().Err(err).Msg("expired preview cleanup failed")
	})
	serverErr := make(chan error, 1)
	go func() {
		log.Info().Str("address", ":"+cfg.Port).Str("environment", cfg.AppEnv).Msg("HTTP server starting")
		serverErr <- app.Listen(":"+cfg.Port, fiber.ListenConfig{DisableStartupMessage: true})
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	exitCode := 0
	select {
	case sig := <-signals:
		log.Info().Str("signal", sig.String()).Msg("shutdown requested")
	case err := <-serverErr:
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Error().Err(err).Msg("HTTP server stopped unexpectedly")
			exitCode = 1
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
		exitCode = 1
	}
	stopQueue()
	pool.Close()
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
