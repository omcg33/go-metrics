package handler

import (
	"bytes"
	"encoding/json"
	"net/http"

	models "github.com/omcg33/go-metrics/internal/model"
)

func (controller *Controller) UpdateMetrics(res http.ResponseWriter, req *http.Request) {
	var buf bytes.Buffer
	var data []models.Metric

	_, err := buf.ReadFrom(req.Body)

	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	if err = json.Unmarshal(buf.Bytes(), &data); err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	if len(data) == 0 {
		http.Error(res, "metrics are required", http.StatusBadRequest)
		return
	}

	for _, metric := range data {
		if metric.ID == "" {
			http.Error(res, "metric name is required", http.StatusNotFound)
			return
		}

		switch metric.MType {
		case models.Gauge:
			if metric.Value == nil {
				http.Error(res, "metric value is required: "+metric.ID, http.StatusBadRequest)
				return
			}
		case models.Counter:
			if metric.Delta == nil {
				http.Error(res, "metric delta is required: "+metric.ID, http.StatusBadRequest)
				return
			}
		default:
			http.Error(res, "invalid metric type", http.StatusBadRequest)
			return
		}
	}

	if err := controller.service.UpdateMetrics(data); err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
}
