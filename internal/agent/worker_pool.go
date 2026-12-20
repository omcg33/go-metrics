package agent

import (
	"context"
	"sync"

	logs "github.com/omcg33/go-metrics/internal/logger"
	"go.uber.org/zap"
)

func RunWorker(ctx context.Context, wg *sync.WaitGroup, reportChan <-chan Report, service *MetricsService, logger *logs.Logger) {
	defer wg.Done()

	for {
		select {
		case report, ok := <-reportChan:
			if !ok {
				return
			}
			if err := service.Report(report); err != nil {
				logger.Error("failed to send report", zap.Error(err))
			}
		case <-ctx.Done():
			return
		}
	}
}
