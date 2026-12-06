package repository

import (
	"encoding/json"
	"os"
	"time"

	renameio "github.com/google/renameio"
	logs "github.com/omcg33/go-metrics/internal/logger"
	models "github.com/omcg33/go-metrics/internal/model"
	"go.uber.org/zap"
)

var _ MetricsRepository = (*MetricsFileRepository)(nil)

type Runner interface {
	Run()
}

type MetricsFileRepositoryConfig struct {
	StoreInterval time.Duration
	Restore       bool
	FilePath      string
}

type MetricsFileRepository struct {
	config  MetricsFileRepositoryConfig
	storage *MetricsMemoryRepository
	logger  *logs.Logger
}

func NewMetricsFileRepository(config MetricsFileRepositoryConfig, storage *MetricsMemoryRepository, logger *logs.Logger) (*MetricsFileRepository, error) {
	r := &MetricsFileRepository{
		config:  config,
		storage: storage,
		logger:  logger,
	}

	logger.Info("MetricsFileRepository initialized")

	if r.config.Restore {
		err := r.restore()

		if err != nil {
			return nil, err
		}
	}

	return r, nil
}

func (r *MetricsFileRepository) restore() error {
	data, err := os.ReadFile(r.config.FilePath)

	if err != nil {
		r.logger.Info("Metrics does not restored.", zap.String("filePath", r.config.FilePath))
		return nil
	}

	var metrics []models.Metric

	if err := json.Unmarshal(data, &metrics); err != nil {
		return err
	}

	for _, metric := range metrics {
		switch metric.MType {
		case models.Gauge:
			r.storage.UpdateGauge(metric.ID, *metric.Value)
		case models.Counter:
			r.storage.UpdateCounter(metric.ID, *metric.Delta)
		}
	}

	r.logger.Info("Metrics restored from file")

	return nil
}

func (r *MetricsFileRepository) save() error {
	gauges, errGauge := r.storage.Gauges()
	if errGauge != nil {
		return errGauge
	}
	counters, errCounter := r.storage.Counters()
	if errCounter != nil {
		return errCounter
	}

	metrics := make([]models.Metric, 0, len(gauges)+len(counters))

	for id, v := range gauges {
		metrics = append(metrics, models.Metric{ID: id, MType: models.Gauge, Value: &v})
	}
	for id, d := range counters {
		metrics = append(metrics, models.Metric{ID: id, MType: models.Counter, Delta: &d})
	}

	data, err := json.Marshal(metrics)

	if err != nil {
		return err
	}

	r.logger.Info("Metrics saved to files")

	return renameio.WriteFile(r.config.FilePath, data, 0666)
}

func (r *MetricsFileRepository) AutoSave() {
	if r.config.StoreInterval == 0 {
		return
	}

	for range time.Tick(r.config.StoreInterval) {
		err := r.save()

		if err != nil {
			r.logger.Fatal("Error saving data to file", zap.Error(err))
		}
	}
}

func (r *MetricsFileRepository) Run() { r.AutoSave() }

func (r *MetricsFileRepository) UpdateMetrics(metrics []models.Metric) error {
	r.storage.UpdateMetrics(metrics)

	if r.config.StoreInterval == 0 {
		err := r.save()

		if err != nil {
			r.logger.Error("Failed to save metrics to file after UpdateMetrics()", zap.Error(err))
			return err
		}
	}

	return nil
}

func (r *MetricsFileRepository) UpdateGauge(name string, value float64) error {
	r.storage.UpdateGauge(name, value)

	if r.config.StoreInterval == 0 {
		err := r.save()

		if err != nil {
			r.logger.Error("Failed to save metrics to file after UpdateGauge()", zap.Error(err))
			return err
		}
	}

	return nil
}

func (r *MetricsFileRepository) UpdateCounter(name string, delta int64) error {
	r.storage.UpdateCounter(name, delta)

	if r.config.StoreInterval == 0 {
		err := r.save()

		if err != nil {
			r.logger.Error("Failed to save metrics to file after UpdateCounter()", zap.Error(err))
			return err
		}
	}

	return nil
}

func (r *MetricsFileRepository) Gauges() (map[string]float64, error) {
	return r.storage.Gauges()
}

func (r *MetricsFileRepository) Counters() (map[string]int64, error) {
	return r.storage.Counters()
}

func (r *MetricsFileRepository) Close() error {
	err := r.save()

	return err
}
