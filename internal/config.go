package internal

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DatabaseURL string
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
	return Config{Port: port, DatabaseURL: databaseURL}, nil
}
