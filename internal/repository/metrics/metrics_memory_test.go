package repository

import (
	"testing"

	logs "github.com/omcg33/go-metrics/internal/logger"
	"github.com/stretchr/testify/assert"
)

func newMemRepo() *MetricsMemoryRepository {
	return NewMetricsMemoryRepository(logs.NewNop())
}

func TestNewMemStorage_NotNil(t *testing.T) {
	assert.NotNil(t, newMemRepo())
}

func TestNewMemStorage_GaugesEmpty(t *testing.T) {
	gauges, err := newMemRepo().Gauges()
	assert.NoError(t, err)
	assert.Empty(t, gauges)
}

func TestNewMemStorage_CountersEmpty(t *testing.T) {
	counters, err := newMemRepo().Counters()
	assert.NoError(t, err)
	assert.Empty(t, counters)
}

func TestUpdateGauge_SetsValue(t *testing.T) {
	s := newMemRepo()
	s.UpdateGauge("Alloc", 1.5)

	gauges, err := s.Gauges()
	assert.NoError(t, err)
	assert.Equal(t, 1.5, gauges["Alloc"])
}

func TestUpdateGauge_OverwritesValue(t *testing.T) {
	s := newMemRepo()
	s.UpdateGauge("Alloc", 1.5)
	s.UpdateGauge("Alloc", 2.5)

	gauges, err := s.Gauges()
	assert.NoError(t, err)
	assert.Equal(t, 2.5, gauges["Alloc"])
}

func TestUpdateCounter_AddsDelta(t *testing.T) {
	s := newMemRepo()
	s.UpdateCounter("PollCount", 10)

	counters, err := s.Counters()
	assert.NoError(t, err)
	assert.Equal(t, int64(10), counters["PollCount"])
}

func TestUpdateCounter_Increments(t *testing.T) {
	s := newMemRepo()
	s.UpdateCounter("PollCount", 10)
	s.UpdateCounter("PollCount", 5)

	counters, err := s.Counters()
	assert.NoError(t, err)
	assert.Equal(t, int64(15), counters["PollCount"])
}

func TestGauges_ReturnsAll(t *testing.T) {
	s := newMemRepo()
	s.UpdateGauge("Alloc", 1)
	s.UpdateGauge("Sys", 2)

	gauges, err := s.Gauges()
	assert.NoError(t, err)
	assert.Equal(t, map[string]float64{"Alloc": 1, "Sys": 2}, gauges)
}

func TestCounters_ReturnsAll(t *testing.T) {
	s := newMemRepo()
	s.UpdateCounter("PollCount", 1)
	s.UpdateCounter("Custom", 2)

	counters, err := s.Counters()
	assert.NoError(t, err)
	assert.Equal(t, map[string]int64{"PollCount": 1, "Custom": 2}, counters)
}
