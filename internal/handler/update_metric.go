package handler

import (
	"net/http"
	"strconv"

	models "github.com/omcg33/go-metrics/internal/model"
)

func (controller *Controller) UpdateMetric(res http.ResponseWriter, req *http.Request) {

	metricType := req.PathValue("type")
	metricName := req.PathValue("name")
	metricValue := req.PathValue("value")

	if metricType != "gauge" && metricType != "counter" {
		http.Error(res, "invalid metric type", http.StatusBadRequest)
		return
	}

	if metricName == "" {
		http.Error(res, "metric name is required", http.StatusBadRequest)
		return
	}

	switch metricType {
	case models.Gauge:
		value, err := strconv.ParseFloat(metricValue, 64)
		if err != nil {
			http.Error(res, "invalid metric value", http.StatusBadRequest)
			return
		}

		if err := controller.service.CreateOrUpdateGauge(metricName, value); err != nil {
			http.Error(res, err.Error(), http.StatusInternalServerError)
			return
		}

	case models.Counter:
		value, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			http.Error(res, "invalid metric value", http.StatusBadRequest)
			return
		}
		if err := controller.service.CreateOrUpdateCounter(metricName, value); err != nil {
			http.Error(res, err.Error(), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(res, "invalid metric type", http.StatusBadRequest)
		return
	}

	res.WriteHeader(http.StatusOK)
}
