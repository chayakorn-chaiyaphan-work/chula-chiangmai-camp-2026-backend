package config

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
)

var liffIDPattern = regexp.MustCompile(`^[0-9]+-[A-Za-z0-9_-]+$`)

type Config struct {
	RichMenus          *line.Menus
	Port               string
	DatabaseURL        string
	LineChannelID      string
	LineChannelSecret  string
	LineAccessToken    string
	LineLIFFID         string
	JWTSecret          []byte
	JWTDuration        time.Duration
	CookieSecure       bool
	AppEnv             string
	CORSAllowedOrigins []string
}

func Load() (*Config, error) {
	var missing []string
	required := func(key string) string {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			missing = append(missing, key)
		}
		return value
	}

	appEnv := strings.ToLower(required("APP_ENV"))
	cfg := &Config{
		Port:               required("PORT"),
		DatabaseURL:        required("DATABASE_URL"),
		LineChannelID:      required("LINE_CHANNEL_ID"),
		LineChannelSecret:  strings.TrimSpace(os.Getenv("LINE_CHANNEL_SECRET")),
		LineAccessToken:    strings.TrimSpace(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")),
		LineLIFFID:         strings.TrimSpace(os.Getenv("LINE_LIFF_ID")),
		JWTSecret:          []byte(required("JWT_SECRET")),
		JWTDuration:        24 * time.Hour,
		CookieSecure:       appEnv == "staging" || appEnv == "production",
		AppEnv:             appEnv,
		CORSAllowedOrigins: splitCSV(required("CORS_ALLOWED_ORIGINS")),
	}

	var problems []string
	switch mode := strings.TrimSpace(os.Getenv("LINE_RICH_MENU_MODE")); mode {
	case "", "off":
	case "admin", "all":
		cfg.RichMenus = &line.Menus{
			AdminOnly:   mode == "admin",
			Guest:       strings.TrimSpace(os.Getenv("LINE_RICH_MENU_GUEST")),
			Participant: strings.TrimSpace(os.Getenv("LINE_RICH_MENU_PARTICIPANT")),
			Staff:       strings.TrimSpace(os.Getenv("LINE_RICH_MENU_STAFF")),
			Mentor:      strings.TrimSpace(os.Getenv("LINE_RICH_MENU_MENTOR")),
			Activity:    strings.TrimSpace(os.Getenv("LINE_RICH_MENU_ACTIVITY")),
			Admin:       strings.TrimSpace(os.Getenv("LINE_RICH_MENU_ADMIN")),
		}
		if err := cfg.RichMenus.Validate(); err != nil {
			problems = append(problems, err.Error())
		}
		if cfg.LineAccessToken == "" {
			problems = append(problems, "LINE_CHANNEL_ACCESS_TOKEN required for rich menus")
		}
	default:
		problems = append(problems, "LINE_RICH_MENU_MODE must be off, admin or all")
	}
	if len(missing) > 0 {
		problems = append(problems, "missing required environment variables: "+strings.Join(missing, ", "))
	}
	if cfg.DatabaseURL != "" {
		u, err := url.Parse(cfg.DatabaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
			problems = append(problems, "DATABASE_URL must be a valid postgres URL")
		}
	}
	if cfg.Port != "" {
		port, err := strconv.Atoi(cfg.Port)
		if err != nil || port < 1 || port > 65535 {
			problems = append(problems, "PORT must be an integer between 1 and 65535")
		}
	}
	if len(cfg.JWTSecret) > 0 && len(cfg.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 bytes")
	}
	if cfg.LineLIFFID != "" && !liffIDPattern.MatchString(cfg.LineLIFFID) {
		problems = append(problems, "LINE_LIFF_ID must be a valid LIFF app ID")
	}
	if cfg.AppEnv != "" && cfg.AppEnv != "development" && cfg.AppEnv != "test" && cfg.AppEnv != "staging" && cfg.AppEnv != "production" {
		problems = append(problems, "APP_ENV must be development, test, staging, or production")
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		problems = append(problems, "CORS_ALLOWED_ORIGINS must contain at least one origin")
	}
	for _, origin := range cfg.CORSAllowedOrigins {
		if origin == "*" {
			continue
		}
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			problems = append(problems, fmt.Sprintf("CORS_ALLOWED_ORIGINS contains invalid origin %q", origin))
		}
	}
	for _, origin := range cfg.CORSAllowedOrigins {
		if origin == "*" {
			problems = append(problems, "CORS_ALLOWED_ORIGINS cannot contain * when cookie authentication is enabled")
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}
	return cfg, nil
}

func NewLogger(appEnv string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	level := zerolog.InfoLevel
	if strings.EqualFold(appEnv, "development") {
		level = zerolog.DebugLevel
	}
	return zerolog.New(os.Stdout).Level(level).With().Timestamp().Str("service", "chula-chiangmai-camp-api").Logger()
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		result = append(result, part)
	}
	return result
}
