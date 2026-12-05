package service

import (
	"testing"

	logs "github.com/omcg33/go-metrics/internal/logger"
	"github.com/stretchr/testify/assert"
)

func newSvc(repo *MockMetricsRepository) *MetricsService {
	return NewService(repo, logs.NewNop())
}

func TestNewService_NotNil(t *testing.T) {
	assert.NotNil(t, newSvc(NewMockMetricsRepository(t)))
}

func TestNewService_SetsRepository(t *testing.T) {
	repo := NewMockMetricsRepository(t)

	assert.Equal(t, repo, newSvc(repo).repository)
}

func TestCreateOrUpdateGauge(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().UpdateGauge("Alloc", 1.5).Return(nil)

	newSvc(repo).CreateOrUpdateGauge("Alloc", 1.5)
}

func TestCreateOrUpdateCounter(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().UpdateCounter("PollCount", int64(10)).Return(nil)

	newSvc(repo).CreateOrUpdateCounter("PollCount", 10)
}

func TestMetrics_Gauges(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	gauges := map[string]float64{"Alloc": 1.5}
	repo.EXPECT().Gauges().Return(gauges, nil)
	repo.EXPECT().Counters().Return(map[string]int64{}, nil)

	got := newSvc(repo).Metrics()

	assert.Equal(t, gauges, got["gauges"])
}

func TestMetrics_Counters(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	counters := map[string]int64{"PollCount": 10}
	repo.EXPECT().Gauges().Return(map[string]float64{}, nil)
	repo.EXPECT().Counters().Return(counters, nil)

	got := newSvc(repo).Metrics()

	assert.Equal(t, counters, got["counters"])
}

func TestGauge(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().Gauges().Return(map[string]float64{"Alloc": 1.5}, nil)

	got, ok := newSvc(repo).Gauge("Alloc")

	assert.Equal(t, []any{1.5, true}, []any{got, ok})
}

func TestGauge_NotFound(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().Gauges().Return(map[string]float64{}, nil)

	_, ok := newSvc(repo).Gauge("Alloc")

	assert.False(t, ok)
}

func TestCounter(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().Counters().Return(map[string]int64{"PollCount": 10}, nil)

	got, ok := newSvc(repo).Counter("PollCount")

	assert.Equal(t, []any{int64(10), true}, []any{got, ok})
}

func TestCounter_NotFound(t *testing.T) {
	repo := NewMockMetricsRepository(t)
	repo.EXPECT().Counters().Return(map[string]int64{}, nil)

	_, ok := newSvc(repo).Counter("PollCount")

	assert.False(t, ok)
}
