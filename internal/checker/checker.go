package checker

import (
	"context"
	"net/http"
	"sync"
)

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
		URL:    url,
		Status: resp.StatusCode,
	}
}

func RunChecks(ctx context.Context, client *http.Client, urls []string, numWorkers int) []Result {
	jobs := make(chan string, len(urls))
	resultsCh := make(chan Result, len(urls))

	var wg sync.WaitGroup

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
