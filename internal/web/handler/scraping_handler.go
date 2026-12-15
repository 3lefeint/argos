package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"argos/pkg/cron"
)

var (
	mu          sync.Mutex
	jobRunning  bool
	lastRunTime time.Time
	lastError   string
)

// ManualScraping starts a price fetch of all active products in the background.
func ManualScraping(w http.ResponseWriter, r *http.Request) {
	slog.Info("manual price fetch requested")

	// Lock the job state
	mu.Lock()
	if jobRunning {
		mu.Unlock()
		http.Error(w, `{"error":"scraping already running"}`, http.StatusConflict)
		return
	}
	jobRunning = true
	mu.Unlock()

	go func() {
		err := runJobSafe()
		mu.Lock()
		jobRunning = false
		lastRunTime = time.Now()
		if err != nil {
			lastError = err.Error()
		} else {
			lastError = ""
		}
		mu.Unlock()
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"message":"scraping job started"}`))
}

// ManualScrapingStatus returns the state of the manually started price fetch.
func ManualScrapingStatus(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	status := map[string]interface{}{
		"running":     jobRunning,
		"lastRunTime": lastRunTime.Format(time.RFC3339),
	}

	if lastError != "" {
		status["lastError"] = lastError
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

func runJobSafe() (err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("manual price fetch panicked", "error", r)
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	cron.RunHourlyJob()
	return nil
}
