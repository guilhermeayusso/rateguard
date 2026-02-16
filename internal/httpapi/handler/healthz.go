package handler

import (
	"encoding/json"
	"net/http"
)

type HealthzResponse struct {
	Status string `json:"status"`
}

func Healthz() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HealthzResponse{Status: "UP"})
	}
}
