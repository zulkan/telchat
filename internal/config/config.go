package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Settings struct {
	TelegramAPIID   int
	TelegramAPIHash string
	DatabaseURL     string
	SecretKey       string
	Algorithm       string
	AccessTokenMins int
	OpenAIAPIKey    string
	OpenAIBaseURL   string
	OpenAIModel     string
	BotToken        string
	BotUpdateMode   string
	Host            string
	Port            int
}

func Load() (*Settings, error) {
	_ = godotenv.Load()

	apiIDRaw := os.Getenv("TELEGRAM_API_ID")
	apiID, err := strconv.Atoi(apiIDRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid TELEGRAM_API_ID: %w", err)
	}

	port := 8000
	if p := os.Getenv("PORT"); p != "" {
		parsed, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid PORT: %w", err)
		}
		port = parsed
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	s := &Settings{
		TelegramAPIID:   apiID,
		TelegramAPIHash: os.Getenv("TELEGRAM_API_HASH"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		SecretKey:       os.Getenv("SECRET_KEY"),
		Algorithm:       "HS256",
		AccessTokenMins: 30,
		OpenAIAPIKey:    os.Getenv("OPENAI_API_KEY"),
		OpenAIBaseURL:   getenvDefault("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIModel:     getenvDefault("OPENAI_MODEL", "gpt-4o-mini"),
		BotToken:        os.Getenv("BOT_TOKEN"),
		BotUpdateMode:   getenvDefault("BOT_UPDATE_MODE", "polling"),
		Host:            host,
		Port:            port,
	}

	if s.TelegramAPIHash == "" || s.DatabaseURL == "" || s.SecretKey == "" {
		return nil, fmt.Errorf("missing required env vars: TELEGRAM_API_HASH, DATABASE_URL, SECRET_KEY")
	}

	s.BotUpdateMode = normalizeBotUpdateMode(s.BotUpdateMode)

	return s, nil
}

func normalizeBotUpdateMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "webhook":
		return "webhook"
	default:
		return "polling"
	}
}

func getenvDefault(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
