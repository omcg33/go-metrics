package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/omcg33/go-metrics/internal/agent"
	logs "github.com/omcg33/go-metrics/internal/logger"
)

func main() {
	logger, err := logs.NewLogger("Info")

	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	config := agent.NewConfig(logger)

	reportTicker := time.NewTicker(time.Duration(config.ReportInterval) * time.Second)
	pollTicker := time.NewTicker(time.Duration(config.PollInterval) * time.Second)
	collector := agent.NewRuntimeCollector(logger)
	service := agent.NewService(config.ServerAddress, logger)
	rateLimit := config.RateLimit
	ctx, cancel := context.WithCancel(context.Background())
	reportChan := make(chan agent.Report, rateLimit)

	defer cancel()
	defer pollTicker.Stop()
	defer reportTicker.Stop()
	defer service.Close()

	var wg sync.WaitGroup

	collector.Collect()

	for i := 0; i < config.RateLimit; i++ {
		wg.Add(1)
		go agent.RunWorker(ctx, &wg, reportChan, service, logger)
	}

	for {
		select {
		case <-pollTicker.C:
			collector.Collect()
		case <-reportTicker.C:
			reportChan <- collector.Report()
		case <-ctx.Done():
			close(reportChan)
			wg.Wait()
			return
		}
	}
}
