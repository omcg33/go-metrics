package handler

import (
	logs "github.com/omcg33/go-metrics/internal/logger"
)

type Controller struct {
	service MetricsService
	logger  *logs.Logger
}

func NewController(service MetricsService, logger *logs.Logger) *Controller {
	return &Controller{
		service: service,
		logger:  logger,
	}
}
