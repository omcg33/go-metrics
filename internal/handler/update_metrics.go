package handler

import (
	"bytes"
	"encoding/json"
	"errors"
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

	var errs []error

	for _, metric := range data {
		if metric.ID == "" {
			errs = append(errs, errors.New("metric name is required"))
		}

		switch metric.MType {
		case models.Gauge:
			if metric.Value == nil {
				errs = append(errs, errors.New("metric value is required: "+metric.ID))
			}
		case models.Counter:
			if metric.Delta == nil {
				errs = append(errs, errors.New("metric delta is require: "+metric.ID))
			}
		default:
			errs = append(errs, errors.New("invalid metric type: "+metric.ID))
		}
	}

	if len(errs) > 0 {
		http.Error(res, errors.Join(errs...).Error(), http.StatusInternalServerError)
		return
	}

	if err := controller.service.UpdateMetrics(data); err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
}
