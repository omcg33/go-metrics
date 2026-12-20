package agent

import "context"

type Service interface {
	Report(Report) error
}

type Report struct {
	gauges   map[string]float64
	counters map[string]int64
}

type Collector interface {
	Collect(ctx context.Context)
	Report() Report
}

type Config struct {
	ServerAddress  string `env:"ADDRESS"`
	ReportInterval int    `env:"REPORT_INTERVAL"`
	PollInterval   int    `env:"POLL_INTERVAL"`
	RateLimit      int    `env:"RATE_LIMIT"`
}
