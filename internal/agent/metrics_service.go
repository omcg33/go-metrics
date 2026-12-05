package agent

import (
	"strings"

	"go.uber.org/zap"
	"resty.dev/v3"

	logs "github.com/omcg33/go-metrics/internal/logger"
	models "github.com/omcg33/go-metrics/internal/model"
)

var _ Service = (*MetricsService)(nil)

type MetricsService struct {
	client *resty.Client
	logger *logs.Logger
}

func NewService(serverAddress string, logger *logs.Logger) *MetricsService {
	if !strings.Contains(serverAddress, "://") {
		serverAddress = "http://" + serverAddress
	}

	client := resty.New().
		SetBaseURL(serverAddress).
		SetRequestMiddlewares(
			resty.MiddlewareRequestCreate,
			gzipMiddleware,
		).
		SetCloseConnection(true)

	return &MetricsService{
		client: client,
		logger: logger,
	}
}

func (service *MetricsService) Close() error {
	return service.client.Close()
}

func (service *MetricsService) Report(report Report) {
	metrics := make([]models.Metric, 0, len(report.gauges)+len(report.counters))

	for name, value := range report.gauges {
		metrics = append(metrics, models.Metric{
			ID:    name,
			MType: models.Gauge,
			Value: &value,
		})
	}
	for name, delta := range report.counters {
		metrics = append(metrics, models.Metric{
			ID:    name,
			MType: models.Counter,
			Delta: &delta,
		})
	}

	if len(metrics) == 0 {
		return
	}

	_, err := service.client.R().
		SetBody(metrics).
		SetHeader("Content-Type", "application/json").
		Post("/updates/")

	if err != nil {
		service.logger.Error("Failed send metrics POST to /updates", zap.Error(err))
	}
}
