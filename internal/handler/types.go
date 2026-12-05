package handler

import models "github.com/omcg33/go-metrics/internal/model"

type MetricsService interface {
	UpdateMetrics(metrics []models.Metric) error
	CreateOrUpdateGauge(name string, value float64) error
	CreateOrUpdateCounter(name string, value int64) error
	Metrics() map[string]interface{}
	Gauge(name string) (float64, bool)
	Counter(name string) (int64, bool)
}
