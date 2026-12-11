package config

import (
	"fmt"
	"os"
)

type Config struct {
	Token string
	PgUrl string
}

func Load() (Config, error) {
	config := Config{}

	token, ok := os.LookupEnv("BOT_TOKEN")
	if !ok || token == "" {
		return Config{}, fmt.Errorf("BOT_TOKEN is required")
	}
	config.Token = token

	pgUrl, ok := os.LookupEnv("PG_URL")
	if !ok || pgUrl == "" {
		return Config{}, fmt.Errorf("PG_URL is requried")
	}
	config.PgUrl = pgUrl

	return config, nil
}
