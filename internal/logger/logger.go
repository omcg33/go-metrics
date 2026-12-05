package logger

import (
	"go.uber.org/zap"
)

type Logger = zap.Logger

// Initialize инициализирует синглтон логера с необходимым уровнем логирования.
func NewLogger(level string) (*Logger, error) {
	// преобразуем текстовый уровень логирования в zap.AtomicLevel
	lvl, err := zap.ParseAtomicLevel(level)

	if err != nil {
		return nil, err
	}
	// создаём новую конфигурацию логера
	cfg := zap.NewProductionConfig()
	// устанавливаем уровень
	cfg.Level = lvl
	// создаём логер на основе конфигурации
	zl, err := cfg.Build()
	if err != nil {
		return nil, err
	}

	return zl, nil
}

func NewNop() *Logger {
	return zap.NewNop()
}
