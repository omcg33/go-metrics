package repository

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
	logs "github.com/omcg33/go-metrics/internal/logger"
	"github.com/omcg33/go-metrics/internal/migrations"
	models "github.com/omcg33/go-metrics/internal/model"
	"go.uber.org/zap"
)

var _ MetricsRepository = (*MetricsPostgressRepository)(nil)

type MetricsPostgressRepositoryConfig struct {
	Dsn string
}

type MetricsPostgressRepository struct {
	config     MetricsPostgressRepositoryConfig
	logger     *logs.Logger
	db         *sql.DB
	classifier *PostgresErrorClassifier
}

func NewMetricsPostgressRepository(config MetricsPostgressRepositoryConfig, logger *logs.Logger) (*MetricsPostgressRepository, error) {
	if err := migrations.Up(config.Dsn); err != nil {
		return nil, err
	}

	db, err := sql.Open("pgx", config.Dsn)
	if err != nil {
		return nil, err
	}

	storage := &MetricsPostgressRepository{
		config:     config,
		logger:     logger,
		db:         db,
		classifier: NewPostgresErrorClassifier(),
	}

	logger.Info("MetricsPostgressRepository initialized")
	return storage, nil
}

func (r *MetricsPostgressRepository) retry(op func() error) error {
	const maxRetries = 3
	var lastError error
	for attempt := 0; attempt < maxRetries; attempt++ {
		err := op()
		if err == nil {
			return nil
		}
		lastError = err
		if r.classifier.Classify(err) == NonRetriable {
			r.logger.Error("Непредвиденная ошибка: %v\n", zap.Error(err))
			return err
		}
	}
	return lastError
}

func (r *MetricsPostgressRepository) UpdateMetrics(metrics []models.Metric) error {
	return r.retry(func() error { return r.updateMetrics(metrics) })
}
func (r *MetricsPostgressRepository) updateMetrics(metrics []models.Metric) error {
	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	for _, m := range metrics {
		switch m.MType {
		case models.Gauge:
			_, err = tx.Exec(`
                INSERT INTO metrics (id, mtype, value) VALUES ($1, $2, $3)
                ON CONFLICT (id, mtype) DO UPDATE SET value = EXCLUDED.value`,
				m.ID, models.Gauge, m.Value)
		case models.Counter:
			_, err = tx.Exec(`
                INSERT INTO metrics (id, mtype, delta) VALUES ($1, $2, $3)
                ON CONFLICT (id, mtype) DO UPDATE SET delta = metrics.delta + EXCLUDED.delta`,
				m.ID, models.Counter, m.Delta)
		}
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *MetricsPostgressRepository) UpdateGauge(name string, value float64) error {
	return r.retry(func() error { return r.updateGauge(name, value) })
}
func (r *MetricsPostgressRepository) updateGauge(name string, value float64) error {
	_, err := r.db.Exec(`
		INSERT INTO metrics (id, mtype, value) VALUES ($1, $2, $3)
		ON CONFLICT (id, mtype) DO UPDATE SET value = EXCLUDED.value`,
		name, models.Gauge, value)
	if err != nil {
		return err
	}

	return nil
}

func (r *MetricsPostgressRepository) UpdateCounter(name string, value int64) error {
	return r.retry(func() error { return r.updateCounter(name, value) })
}
func (r *MetricsPostgressRepository) updateCounter(name string, value int64) error {
	_, err := r.db.Exec(`
		INSERT INTO metrics (id, mtype, delta) VALUES ($1, $2, $3)
		ON CONFLICT (id, mtype) DO UPDATE SET delta = metrics.delta + EXCLUDED.delta`,
		name, models.Counter, value)
	if err != nil {
		return err
	}

	return nil
}

func (r *MetricsPostgressRepository) Gauges() (map[string]float64, error) {
	rows, err := r.db.Query("SELECT id, value FROM metrics WHERE mtype = $1", models.Gauge)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	metrics := make(map[string]float64)

	for rows.Next() {
		var name string
		var value float64

		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}

		metrics[name] = value
	}

	if err = rows.Err(); err != nil {
		return metrics, err
	}

	return metrics, nil
}
func (r *MetricsPostgressRepository) Counters() (map[string]int64, error) {
	rows, err := r.db.Query("SELECT id, delta FROM metrics WHERE mtype = $1", models.Counter)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	metrics := make(map[string]int64)

	for rows.Next() {
		var name string
		var value int64

		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}

		metrics[name] = value
	}

	if err = rows.Err(); err != nil {
		return metrics, err
	}

	return metrics, nil
}

func (r *MetricsPostgressRepository) Ping(ctx context.Context) error { return r.db.PingContext(ctx) }
func (r *MetricsPostgressRepository) Close() error                   { return r.db.Close() }
