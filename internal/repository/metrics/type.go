package repository

import models "github.com/omcg33/go-metrics/internal/model"

type MetricsRepository interface {
	UpdateMetrics(metrics []models.Metric) error
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, delta int64) error
	Gauges() (map[string]float64, error)
	Counters() (map[string]int64, error)
	Close() error
}
