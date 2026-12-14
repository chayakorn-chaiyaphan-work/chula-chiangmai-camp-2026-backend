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
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/activities"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/admin"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/auth"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/camp"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/groups"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/liffdev"
	linemodule "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/participants"
	profilesmodule "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/profiles"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/scores"
	staffmodule "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/staff"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

const shutdownTimeout = 10 * time.Second

func main() {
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
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTDuration)
	cookieManager := session.NewCookieManager(cfg.CookieSecure)

	authService := auth.NewService(queries, lineClient, tokenManager)
	authHandler := auth.NewHandler(authService, cookieManager)
	authProfileHandler := auth.NewProfileHandler(queries)
	campProfileHandler := profilesmodule.NewHandler(queries)
	participantHandler := participants.NewHandler(queries)
	groupHandler := groups.NewHandler(groups.NewService(pool, queries))
	scoreHandler := scores.NewHandler(scores.NewService(pool, queries))
	activityHandler := activities.NewHandler(queries)
	activityAdminHandler := activities.NewAdminHandler(activities.NewService(pool, queries))
	announcementHandler := admin.NewAnnouncementHandler(admin.NewAnnouncementService(pool, queries, lineClient))
	adminUserHandler := admin.NewUserHandler(queries)
	staffProfileHandler := staffmodule.NewProfileHandler(pool, queries)
	webhookHandler := linemodule.NewWebhookHandler(cfg.LineChannelSecret, log)

	app := fiber.New(fiber.Config{
		AppName:      "chula-chiangmai-camp-api",
		BodyLimit:    1 << 20,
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
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "X-Request-ID"},
		ExposeHeaders:    []string{appmiddleware.RequestIDHeader},
		AllowCredentials: true,
		MaxAge:           600,
	}))
	trustedOrigin := appmiddleware.RequireTrustedOrigin(cfg.CORSAllowedOrigins)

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
	app.Post("/line/webhook", webhookHandler.Handle)
	app.Post("/auth/line", trustedOrigin, authHandler.LineLogin)

	authenticated := app.Group("", appmiddleware.Authenticate(tokenManager, queries))
	authenticated.Use(trustedOrigin)
	authenticated.Post("/auth/logout", authHandler.Logout)
	authenticated.Get("/me", authProfileHandler.Me)
	authenticated.Get("/profiles/:id", campProfileHandler.Get)
	authenticated.Post("/register", participantHandler.Register)
	authenticated.Get("/groups/me", groupHandler.MyGroup)
	authenticated.Get("/groups/me/profiles", groupHandler.MyGroupProfiles)
	authenticated.Get("/scoreboard", scoreHandler.Scoreboard)
	authenticated.Get("/activities", activityHandler.List)
	authenticated.Post("/activities/:id/check-in", activityHandler.CheckIn)
	authenticated.Get("/announcements", announcementHandler.ListForUser)
	staffRoutes := authenticated.Group("/staff", appmiddleware.RequireStaff)
	staffRoutes.Get("/profiles", staffProfileHandler.List)
	staffRoutes.Get("/directory", staffProfileHandler.Directory)

	adminRoutes := authenticated.Group("/admin", appmiddleware.RequireAdmin)
	campAPI := camp.API{Pool: pool}
	campAPI.Register(authenticated, adminRoutes)
	adminRoutes.Get("/users", adminUserHandler.List)
	adminRoutes.Get("/groups", groupHandler.ListAdmin)
	adminRoutes.Post("/groups", groupHandler.Create)
	adminRoutes.Post("/groups/assign", groupHandler.Assign)
	adminRoutes.Get("/scores", scoreHandler.ListAdmin)
	adminRoutes.Post("/scores", scoreHandler.Add)
	adminRoutes.Put("/staff/:id/profile", staffProfileHandler.Update)
	adminRoutes.Get("/activities", activityAdminHandler.List)
	adminRoutes.Post("/activities", activityAdminHandler.Create)
	adminRoutes.Patch("/activities/:id", activityAdminHandler.Update)
	adminRoutes.Get("/announcements", announcementHandler.ListAdmin)
	adminRoutes.Post("/announcements", announcementHandler.Publish)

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
	pool.Close()
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
