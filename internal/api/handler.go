package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gowtham-sekar/url-health-checker/internal/checker"
	"github.com/gowtham-sekar/url-health-checker/internal/store"
)

type ResultStore interface {
	SaveResults(ctx context.Context, url string, status int, errMsg string) error
	ListResults(ctx context.Context, limit int) ([]store.Record, error)
}

type CheckRequest struct {
	URLs []string `json:"urls"`
}

func CheckHandler(client *http.Client, s ResultStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit

		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if len(req.URLs) == 0 {
			http.Error(w, "urls list cannot be empty", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()

		results := checker.RunChecks(ctx, client, req.URLs, 3)

		for _, res := range results{
			if err := s.SaveResults(ctx, res.URL, res.Status, res.Error); err != nil{
				log.Printf("failed to save results for %v: %v", res.URL, res.Error)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(results); err != nil {
			log.Printf("failed to encode response: %v", err)
		}
	}
}

func HistoryHandler(s ResultStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed <= 0 {
				http.Error(w, "limit must be a positive integer", http.StatusBadRequest)
				return
			}
			limit = parsed
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		records, err := s.ListResults(ctx, limit)
		if err != nil {
			log.Printf("failed to list results: %v", err)
			http.Error(w, "failed to load history", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(records); err != nil {
			log.Printf("failed to encode history: %v", err)
		}
	}
}
