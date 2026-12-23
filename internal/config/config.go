package config

import (
	"errors"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type BotConfig struct {
	Token       string
	URL         string
	TimeoutHTTP time.Duration
}

func LoadConfig() (*BotConfig, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}
	token := os.Getenv("TGBOT_TOKEN")
	if token == "" {
		return nil, errors.New("can`t get token")
	}

	url := os.Getenv("URL_OPENMETEO")
	if url == "" {
		url = "https://api.open-meteo.com/v1/forecast" //default
	}

	time1 := os.Getenv("TIMEOUT")
	if time1 == "" {
		return nil, errors.New("can`t get timeout")
	}
	timeout, err := time.ParseDuration(time1)
	if err != nil {
		return nil, err
	}
	conf := &BotConfig{
		Token:       token,
		URL:         url,
		TimeoutHTTP: timeout,
	}
	return conf, nil
}
