package agent

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"

	logs "github.com/omcg33/go-metrics/internal/logger"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"go.uber.org/zap"
)

var _ Collector = (*RuntimeCollector)(nil)

type GaugeReader func(ms runtime.MemStats) float64
type CounterReader func() int64

type RuntimeCollector struct {
	logger         *logs.Logger
	mu             sync.RWMutex
	gaugeReaders   map[string]GaugeReader
	counterReaders map[string]CounterReader
	gauges         map[string]float64
	counters       map[string]int64
	isWorkerActive atomic.Bool
}

func NewRuntimeCollector(logger *logs.Logger) *RuntimeCollector {
	c := &RuntimeCollector{
		logger:   logger,
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}

	c.gaugeReaders = map[string]GaugeReader{
		"Alloc": func(ms runtime.MemStats) float64 {
			return float64(ms.Alloc)
		},
		"BuckHashSys": func(ms runtime.MemStats) float64 {
			return float64(ms.BuckHashSys)
		},
		"Frees": func(ms runtime.MemStats) float64 {
			return float64(ms.Frees)
		},
		"GCCPUFraction": func(ms runtime.MemStats) float64 {
			return float64(ms.GCCPUFraction)
		},
		"GCSys": func(ms runtime.MemStats) float64 {
			return float64(ms.GCSys)
		},
		"HeapAlloc": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapAlloc)
		},
		"HeapIdle": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapIdle)
		},
		"HeapInuse": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapInuse)
		},
		"HeapObjects": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapObjects)
		},
		"HeapReleased": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapReleased)
		},
		"HeapSys": func(ms runtime.MemStats) float64 {
			return float64(ms.HeapSys)
		},
		"LastGC": func(ms runtime.MemStats) float64 {
			return float64(ms.LastGC)
		},
		"Lookups": func(ms runtime.MemStats) float64 {
			return float64(ms.Lookups)
		},
		"MCacheInuse": func(ms runtime.MemStats) float64 {
			return float64(ms.MCacheInuse)
		},
		"MCacheSys": func(ms runtime.MemStats) float64 {
			return float64(ms.MCacheSys)
		},
		"MSpanInuse": func(ms runtime.MemStats) float64 {
			return float64(ms.MSpanInuse)
		},
		"MSpanSys": func(ms runtime.MemStats) float64 {
			return float64(ms.MSpanSys)
		},
		"Mallocs": func(ms runtime.MemStats) float64 {
			return float64(ms.Mallocs)
		},
		"NextGC": func(ms runtime.MemStats) float64 {
			return float64(ms.NextGC)
		},
		"NumForcedGC": func(ms runtime.MemStats) float64 {
			return float64(ms.NumForcedGC)
		},
		"NumGC": func(ms runtime.MemStats) float64 {
			return float64(ms.NumGC)
		},
		"OtherSys": func(ms runtime.MemStats) float64 {
			return float64(ms.OtherSys)
		},
		"PauseTotalNs": func(ms runtime.MemStats) float64 {
			return float64(ms.PauseTotalNs)
		},
		"StackInuse": func(ms runtime.MemStats) float64 {
			return float64(ms.StackInuse)
		},
		"StackSys": func(ms runtime.MemStats) float64 {
			return float64(ms.StackSys)
		},
		"Sys": func(ms runtime.MemStats) float64 {
			return float64(ms.Sys)
		},
		"TotalAlloc": func(ms runtime.MemStats) float64 {
			return float64(ms.TotalAlloc)
		},
		"RandomValue": func(ms runtime.MemStats) float64 {
			return rand.Float64()
		},
	}

	c.counterReaders = map[string]CounterReader{
		"PollCount": func() int64 {
			c.counters["PollCount"]++
			return c.counters["PollCount"]
		},
	}

	return c
}

func (c *RuntimeCollector) collectRuntimeMetrics() {
	var m runtime.MemStats

	runtime.ReadMemStats(&m)

	c.logger.Info("Collecting metrics")

	c.mu.Lock()
	defer c.mu.Unlock()
	for name, reader := range c.gaugeReaders {
		c.gauges[name] = reader(m)
	}

	for name, reader := range c.counterReaders {
		c.counters[name] = reader()
	}
}

func (c *RuntimeCollector) collectHostMetrics(ctx context.Context) {
	defer c.isWorkerActive.Store(false)

	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		c.logger.Error("Failed to get virtual memory", zap.Error(err))
	}

	percent, err := cpu.PercentWithContext(ctx, 0, true)
	if err != nil {
		c.logger.Error("Failed to get CPU utilization", zap.Error(err))
	}

	if ctx.Err() != nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if vm != nil {
		c.gauges["TotalMemory"] = float64(vm.Total)
		c.gauges["FreeMemory"] = float64(vm.Free)
	}

	for i, value := range percent {
		c.gauges[fmt.Sprintf("CPUutilization%d", i+1)] = value
	}
}

func (c *RuntimeCollector) Collect(ctx context.Context) {
	c.collectRuntimeMetrics()

	if !c.isWorkerActive.CompareAndSwap(false, true) {
		return
	}

	go c.collectHostMetrics(ctx)
}

func (c *RuntimeCollector) Report() Report {
	c.logger.Info("Report created")

	c.mu.RLock()
	defer c.mu.RUnlock()
	report := Report{
		gauges:   c.gauges,
		counters: c.counters,
	}

	return report
}
