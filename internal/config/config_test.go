package config

import "testing"

func TestLoadRequiresConfiguration(t *testing.T) {
	keys := []string{
		"PORT", "DATABASE_URL", "LINE_CHANNEL_ID", "LINE_CHANNEL_SECRET",
		"LINE_CHANNEL_ACCESS_TOKEN", "JWT_SECRET", "APP_ENV", "CORS_ALLOWED_ORIGINS",
	}
	for _, key := range keys {
		t.Setenv(key, "")
	}
	if _, err := Load(); err == nil {
		t.Fatal("Load() expected an error for missing configuration")
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgresql://user:pass@example.com/camp?sslmode=require")
	t.Setenv("LINE_CHANNEL_ID", "123456")
	t.Setenv("LINE_CHANNEL_SECRET", "secret")
	t.Setenv("LINE_CHANNEL_ACCESS_TOKEN", "token")
	t.Setenv("LINE_LIFF_ID", "1234567890-AbCdEfGh")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("APP_ENV", "development")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, http://localhost:3000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.CORSAllowedOrigins) != 1 {
		t.Fatalf("origins = %v, want one unique origin", cfg.CORSAllowedOrigins)
	}
	if cfg.LineLIFFID != "1234567890-AbCdEfGh" {
		t.Fatalf("LINE LIFF ID = %q", cfg.LineLIFFID)
	}
	if cfg.CookieSecure {
		t.Fatal("development cookie must support local HTTP")
	}
}

func TestLoadUsesSecureCookiesOutsideDevelopment(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgresql://user:pass@example.com/camp?sslmode=require")
	t.Setenv("LINE_CHANNEL_ID", "123456")
	t.Setenv("LINE_CHANNEL_SECRET", "secret")
	t.Setenv("LINE_CHANNEL_ACCESS_TOKEN", "token")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("APP_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://camp.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.CookieSecure {
		t.Fatal("production cookie must require HTTPS")
	}
}

func TestLoadRejectsWildcardOriginForCookieAuth(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgresql://user:pass@example.com/camp?sslmode=require")
	t.Setenv("LINE_CHANNEL_ID", "123456")
	t.Setenv("LINE_CHANNEL_SECRET", "secret")
	t.Setenv("LINE_CHANNEL_ACCESS_TOKEN", "token")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("APP_ENV", "development")
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected wildcard origin error")
	}
}

func TestLoginOnlyConfiguration(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://localhost/camp")
	t.Setenv("APP_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://camp.example.org")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	t.Setenv("LINE_CHANNEL_ID", "123456")
	t.Setenv("LINE_LIFF_ID", "")
	t.Setenv("LINE_CHANNEL_SECRET", "")
	t.Setenv("LINE_CHANNEL_ACCESS_TOKEN", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LineChannelSecret != "" || cfg.LineAccessToken != "" {
		t.Fatal("unexpected LINE messaging configuration")
	}
	t.Setenv("LINE_CHANNEL_ID", "")
	if _, err = Load(); err == nil {
		t.Fatal("LINE Login channel is still required")
	}
}
