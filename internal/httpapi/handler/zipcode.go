package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi"
)

var zipRe = regexp.MustCompile(`^\d{8}$`)

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func ZipCode() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zipcode := chi.URLParam(r, "zipcode")

		// Basic validation: ViaCEP expects 8 digits without dash
		if !zipRe.MatchString(zipcode) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(apiError{
				Error:   "invalid_zipcode",
				Message: "zipcode must have 8 digits (e.g. 01001000)",
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		url := fmt.Sprintf("https://viacep.com.br/ws/%s/json", zipcode)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(apiError{Error: "request_build_failed", Message: err.Error()})
			return
		}

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(apiError{Error: "upstream_failed", Message: err.Error()})
			return
		}
		defer res.Body.Close()

		if res.StatusCode >= 400 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(apiError{Error: "upstream_error", Message: "ViaCEP returned an error"})
			return
		}

		body, err := io.ReadAll(res.Body)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(apiError{Error: "read_failed", Message: err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
}
