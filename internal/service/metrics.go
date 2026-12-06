package service

import (
	logs "github.com/omcg33/go-metrics/internal/logger"
	models "github.com/omcg33/go-metrics/internal/model"
	"go.uber.org/zap"
)

type MetricsService struct {
	repository MetricsRepository
	logger     *logs.Logger
}

func NewService(repository MetricsRepository, logger *logs.Logger) *MetricsService {
	return &MetricsService{
		repository: repository,
		logger:     logger,
	}
}

func (s *MetricsService) UpdateMetrics(metrics []models.Metric) error {
	return s.repository.UpdateMetrics(metrics)
}

func (s *MetricsService) Gauge(name string) (float64, bool) {
	gauges, err := s.repository.Gauges()

	if err != nil {
		s.logger.Error("Failed to get Gauge", zap.String("name", name), zap.Error(err))
		return 0, false
	}

	value, ok := gauges[name]

	return value, ok
}

func (s *MetricsService) Counter(name string) (int64, bool) {
	counters, err := s.repository.Counters()

	if err != nil {
		s.logger.Error("Failed to get Counter", zap.String("name", name), zap.Error(err))
		return 0, false
	}

	value, ok := counters[name]

	return value, ok
}

func (s *MetricsService) CreateOrUpdateGauge(name string, value float64) error {
	err := s.repository.UpdateGauge(name, value)
	if err != nil {
		s.logger.Error("Failed to update Gauge", zap.String("name", name), zap.Error(err))
	}

	return err
}

func (s *MetricsService) CreateOrUpdateCounter(name string, value int64) error {
	err := s.repository.UpdateCounter(name, value)
	if err != nil {
		s.logger.Error("Failed to update Counter", zap.String("name", name), zap.Error(err))
	}

	return err
}

func (s *MetricsService) Metrics() map[string]interface{} {
	metrics := make(map[string]interface{})

	gauges, errGauge := s.repository.Gauges()
	counters, errCounter := s.repository.Counters()

	if errGauge != nil || errCounter != nil {
		s.logger.Error("Failed to get Gauges or Counters", zap.Error(errGauge), zap.Error(errCounter))
		return nil
	}

	metrics["gauges"] = gauges
	metrics["counters"] = counters

	return metrics
}
