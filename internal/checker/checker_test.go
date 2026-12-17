package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckURL_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	res := CheckURL(context.Background(), ts.Client(), ts.URL)

	if res.Error != "" {
		t.Fatalf("expected no error, got %q", res.Error)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Status)
	}
}

func TestCheckURL_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	res := CheckURL(ctx, ts.Client(), ts.URL)

	if res.Error == "" {
		t.Fatal("expected timeout error, got none")
	}
	if res.Status != 0 {
		t.Fatalf("expected status 0 on error, got %d", res.Status)
	}
}

func TestRunChecks(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	urls := []string{ts.URL, ts.URL, ts.URL}
	results := RunChecks(context.Background(), ts.Client(), urls, 2)

	if len(results) != len(urls) {
		t.Fatalf("expected %d results, got %d", len(urls), len(results))
	}
	for _, r := range results {
		if r.Status != http.StatusOK || r.Error != "" {
			t.Errorf("unexpected result: %+v", r)
		}
	}
}
