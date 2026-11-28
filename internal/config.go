package internal

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	TelegramUserID int64
}

// LoadConfig reads required process settings; Compose supplies the root .env.
func LoadConfig() (Config, error) {
	port := os.Getenv("HTTP_SERVER_PORT")
	if port == "" {
		return Config{}, errors.New("HTTP_SERVER_PORT is not set")
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("HTTP_SERVER_PORT must be a number from 1 to 65535, got %q", port)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	telegramUserID, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("TG_USER_ID")), 10, 64)
	if err != nil || telegramUserID <= 0 {
		return Config{}, errors.New("TG_USER_ID must be a positive numeric Telegram user ID")
	}
	return Config{Port: port, DatabaseURL: databaseURL, TelegramUserID: telegramUserID}, nil
}
