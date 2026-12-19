package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gowtham-sekar/url-health-checker/internal/checker"
	"github.com/gowtham-sekar/url-health-checker/internal/store"
)

type fakeStore struct {
	records []store.Record
}

func (f *fakeStore) SaveResults(ctx context.Context, url string, status int, errMsg string) error {
	f.records = append(f.records, store.Record{
		URL:    url,
		Status: status,
		Error:  errMsg,
	})
	return nil
}

func (f *fakeStore) ListResults(ctx context.Context, limit int) ([]store.Record, error) {
	return f.records, nil
}

func TestCheckHandler_OK(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	body, _ := json.Marshal(CheckRequest{URLs: []string{ts.URL}})
	req := httptest.NewRequest(http.MethodPost, "/check", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler := CheckHandler(ts.Client(), &fakeStore{})
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var results []checker.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if len(results) != 1 || results[0].Status != http.StatusOK {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestCheckHandler_EmptyURLs(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/check", bytes.NewBufferString(`{"urls":[]}`))
	rec := httptest.NewRecorder()

	CheckHandler(&http.Client{}, &fakeStore{}).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestCheckHandler_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/check", bytes.NewBufferString(`{not-json`))
	rec := httptest.NewRecorder()

	CheckHandler(&http.Client{}, &fakeStore{}).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
