package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type CheckRequest struct {
	URLs []string `json:"urls"`
}

type Result struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Error  string `json:"error,omitempty"`
}

func CheckURL(ctx context.Context, client *http.Client, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil {
		return Result{URL: url, Error: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil {
		return Result{URL: url, Error: err.Error()}
	}
	defer resp.Body.Close()

	return Result{
		URL: url, Status: resp.StatusCode,
	}
}

func runChecks(ctx context.Context, client *http.Client, urls []string, numWorkers int) []Result {
	jobs := make(chan string, len(urls))
	resultsCh := make(chan Result, len(urls))

	wg := sync.WaitGroup{}

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for targetURL := range jobs {
				resultsCh <- CheckURL(ctx, client, targetURL)
			}
		}()
	}

	for _, url := range urls {
		jobs <- url
	}

	close(jobs)

	wg.Wait()
	close(resultsCh)

	var results []Result
	for res := range resultsCh {
		results = append(results, res)
	}
	return results
}

func checkHandler(client *http.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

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

		results := runChecks(ctx, client, req.URLs, 3)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(results); err != nil {
			log.Printf("failed to encode response: %v", err)
		}
	}
}

func main() {
	client := &http.Client{}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /check", checkHandler(client))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("Server listening on port: 8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gracefully!")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("Server stopped cleanly!")
}
