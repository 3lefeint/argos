package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetScrapingState() {
	mu.Lock()
	jobRunning = false
	lastError = ""
	mu.Unlock()
}

func TestManualScraping_ReturnsAccepted(t *testing.T) {
	resetScrapingState()
	defer resetScrapingState()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/scrape", nil)
	w := httptest.NewRecorder()
	ManualScraping(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d", w.Code, http.StatusAccepted)
	}
}

func TestManualScraping_ConflictWhenAlreadyRunning(t *testing.T) {
	resetScrapingState()
	mu.Lock()
	jobRunning = true
	mu.Unlock()
	defer resetScrapingState()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/scrape", nil)
	w := httptest.NewRecorder()
	ManualScraping(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", w.Code, http.StatusConflict)
	}
}

func TestManualScrapingStatus_ReturnsJSON(t *testing.T) {
	resetScrapingState()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/scrape/status", nil)
	w := httptest.NewRecorder()
	ManualScrapingStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if _, ok := resp["running"]; !ok {
		t.Error("response missing 'running' field")
	}
	if _, ok := resp["lastRunTime"]; !ok {
		t.Error("response missing 'lastRunTime' field")
	}
}

func TestManualScrapingStatus_ShowsLastError(t *testing.T) {
	resetScrapingState()
	mu.Lock()
	lastError = "something went wrong"
	mu.Unlock()
	defer resetScrapingState()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/scrape/status", nil)
	w := httptest.NewRecorder()
	ManualScrapingStatus(w, req)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["lastError"] != "something went wrong" {
		t.Errorf("lastError = %q, want %q", resp["lastError"], "something went wrong")
	}
}
