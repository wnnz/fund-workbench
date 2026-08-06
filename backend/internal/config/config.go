package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment           string
	Host                  string
	Port                  int
	DatabaseURL           string
	SessionCookieName     string
	SessionTTL            time.Duration
	CookieSecure          bool
	DataProvider          string
	TushareToken          string
	SyncTimezone          string
	FrontendDist          string
	AIConfigEncryptionKey string
}

func Load() (Config, error) {
	_ = godotenv.Load(".env", "../.env", "../../.env")
	databaseURL, err := databaseURL(os.Getenv("DATABASE_URL"), os.Getenv("APP_DATABASE_HOST"))
	if err != nil {
		return Config{}, err
	}

	port, err := strconv.Atoi(getenv("APP_PORT", "50007"))
	if err != nil {
		return Config{}, fmt.Errorf("APP_PORT must be a number: %w", err)
	}
	ttlHours, err := strconv.Atoi(getenv("SESSION_TTL_HOURS", "168"))
	if err != nil || ttlHours < 1 {
		return Config{}, fmt.Errorf("SESSION_TTL_HOURS must be a positive number")
	}
	cookieSecure, err := strconv.ParseBool(getenv("COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("COOKIE_SECURE must be true or false")
	}

	cfg := Config{
		Environment:           getenv("APP_ENV", "development"),
		Host:                  getenv("APP_HOST", "0.0.0.0"),
		Port:                  port,
		DatabaseURL:           databaseURL,
		SessionCookieName:     getenv("SESSION_COOKIE_NAME", "fund_session"),
		SessionTTL:            time.Duration(ttlHours) * time.Hour,
		CookieSecure:          cookieSecure,
		DataProvider:          getenv("DATA_PROVIDER", "eastmoney"),
		TushareToken:          os.Getenv("TUSHARE_TOKEN"),
		SyncTimezone:          getenv("SYNC_TIMEZONE", "Asia/Shanghai"),
		FrontendDist:          getenv("FRONTEND_DIST", "frontend/dist"),
		AIConfigEncryptionKey: os.Getenv("AI_CONFIG_ENCRYPTION_KEY"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required; copy .env.example to .env and set the PostgreSQL password")
	}
	return cfg, nil
}

func databaseURL(value, hostOverride string) (string, error) {
	if value == "" || hostOverride == "" {
		return value, nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("DATABASE_URL is invalid: %w", err)
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return "", fmt.Errorf("DATABASE_URL must use the postgres or postgresql scheme")
	}
	parsed.Host = hostOverride
	return parsed.String(), nil
}

func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
