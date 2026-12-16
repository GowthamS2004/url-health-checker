package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type CheckRequest struct{
	URLs[] string `json:"urls"`
}

type Result struct{
	URL string `json:"url"`
	Status int `json:"status"`
	Error string `json:"error,omitempty"`
}

func CheckURL(ctx context.Context, client *http.Client, url string) Result{
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil{
		return Result{URL: url, Error: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil{
		return Result{URL: url, Error: err.Error()}
	}
	defer resp.Body.Close()

	return Result{
		URL: url, Status: resp.StatusCode,
	}
}

func runChecks(ctx context.Context, client *http.Client, urls []string, numWorkers int) []Result{
	jobs := make(chan string, len(urls))
	resultsCh := make(chan Result, len(urls))

	wg := sync.WaitGroup{}

	for range numWorkers{
		wg.Add(1)
		go func() {
			defer wg.Done()
			for targetURL := range jobs{
				resultsCh <- CheckURL(ctx, client, targetURL)
			}
		}()
	}

	for _, url := range urls{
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

func checkHandler(client *http.Client) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost{
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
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
	http.HandleFunc("/check", checkHandler(client))

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
