package config

import (
	"errors"
	flag "flag"
	"os"
	"time"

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
	flag.IntVar(&cfg.StoreIntervalInt, "i", 300, "Интервал времени в секундах, по истечении которого текущие показания сервера сохраняются на диск")
	flag.StringVar(&cfg.FileStoragePath, "f", "./temp.txt", "Путь до файла, куда сохраняются текущие значения")
	flag.BoolVar(&cfg.Restore, "r", false, "Следует ли загружать ранее сохранённые значения из указанного файла при старте сервера?")
	flag.StringVar(&cfg.DatabaseDsn, "d", "", "Строка подключения к базе данных")
	flag.Parse()

	err := env.Parse(cfg)

	if err != nil {
		logger.Fatal("Failed to parse config", zap.Error(err))
	}

	cfg.StoreInterval = time.Duration(cfg.StoreIntervalInt) * time.Second

	return cfg
}
