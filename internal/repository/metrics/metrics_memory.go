package repository

import (
	"maps"
	"sync"

	logs "github.com/omcg33/go-metrics/internal/logger"
	models "github.com/omcg33/go-metrics/internal/model"
)

var _ MetricsRepository = (*MetricsMemoryRepository)(nil)

type MetricsMemoryRepository struct {
	logger   *logs.Logger
	mu       sync.RWMutex
	gauges   map[string]float64
	counters map[string]int64
}

func NewMetricsMemoryRepository(logger *logs.Logger) *MetricsMemoryRepository {
	logger.Info("MetricsMemoryRepository initialized")

	return &MetricsMemoryRepository{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
		logger:   logger,
	}
}
func (r *MetricsMemoryRepository) UpdateMetrics(metrics []models.Metric) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, m := range metrics {
		switch m.MType {
		case models.Gauge:
			r.gauges[m.ID] = *m.Value
		case models.Counter:
			r.counters[m.ID] += *m.Delta
		}
	}
	return nil
}

func (r *MetricsMemoryRepository) UpdateGauge(name string, value float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gauges[name] = value
	return nil
}

func (r *MetricsMemoryRepository) UpdateCounter(name string, delta int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counters[name] += delta
	return nil
}

func (r *MetricsMemoryRepository) Gauges() (map[string]float64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return maps.Clone(r.gauges), nil
}

func (r *MetricsMemoryRepository) Counters() (map[string]int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return maps.Clone(r.counters), nil
}

func (r *MetricsMemoryRepository) Close() error {
	return nil
}
