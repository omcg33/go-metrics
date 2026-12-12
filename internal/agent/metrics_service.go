package agent

import (
	"strings"
	"time"

	"go.uber.org/zap"
	"resty.dev/v3"

	logs "github.com/omcg33/go-metrics/internal/logger"
	models "github.com/omcg33/go-metrics/internal/model"
)

var _ Service = (*MetricsService)(nil)

type MetricsServiceConfig struct {
	ServerAddress string
	Key           string
}

type MetricsService struct {
	client *resty.Client
	logger *logs.Logger
}

var delays = []time.Duration{
	1 * time.Second,
	3 * time.Second,
	5 * time.Second,
}

func NewService(config MetricsServiceConfig, logger *logs.Logger) *MetricsService {
	if !strings.Contains(config.ServerAddress, "://") {
		config.ServerAddress = "http://" + config.ServerAddress
	}

	client := resty.New().
		SetRetryCount(3).
		SetRetryDelayStrategy(
			func(res *resty.Response, err error) (time.Duration, error) {
				attempt := 0
				if res != nil && res.Request != nil {
					attempt = res.Request.Attempt
				}

				if attempt > 0 && attempt <= len(delays) {
					return delays[attempt-1], nil
				}

				return 1 * time.Second, nil
			},
		).
		SetRetryAllowNonIdempotent(true).
		AddRetryConditions(
			func(res *resty.Response, err error) bool {
				return err != nil
			},
		).
		AddRetryHooks(func(resp *resty.Response, err error) {
			logger.Info("Retrying request... \n")
		}).
		SetBaseURL(config.ServerAddress).
		SetRequestMiddlewares(
			resty.MiddlewareRequestCreate,
			gzipMiddleware,
			signMiddleware(config.Key),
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

	service.logger.Info("Send metrics to server")
	_, err := service.client.R().
		SetBody(metrics).
		SetHeader("Content-Type", "application/json").
		Post("/updates/")

	if err != nil {
		service.logger.Error("Failed send metrics POST to /updates", zap.Error(err))
	}
}
