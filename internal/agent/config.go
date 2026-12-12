package agent

import (
	"errors"
	flag "flag"
	"os"

	env "github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
	logs "github.com/omcg33/go-metrics/internal/logger"
	"go.uber.org/zap"
)

func NewConfig(logger *logs.Logger) *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		logger.Fatal("Error loading .env file - ", zap.Error(err))
	}

	cfg := &Config{}

	flag.StringVar(&cfg.ServerAddress, "a", "localhost:8080", "Адрес сервера")
	flag.StringVar(&cfg.Key, "k", "", "Ключ для подписи")
	flag.IntVar(&cfg.ReportInterval, "r", 10, "Частота отправки метрик на сервер")
	flag.IntVar(&cfg.PollInterval, "p", 2, "Частота опроса метрик из пакета")
	flag.Parse()

	err := env.Parse(cfg)

	if err != nil {
		logger.Fatal("Failed to parse envs", zap.Error(err))
	}

	return cfg
}
