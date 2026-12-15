package web

import (
	"argos/api"
	"argos/internal/logging"
	"argos/internal/util"
	"argos/internal/web/handler"
	"argos/internal/web/middleware"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

func Server(PORT string, dbConn *sql.DB) {
	r := mux.NewRouter()
	r.Use(middleware.AccessLogMiddleware)

	lineWidth := 80
	fmt.Printf("\n")
	for _, text := range []string{
		"⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡",
		"🚀     Server starting at localhost:" + PORT + "     🚀",
		"⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡⚡",
	} {
		fmt.Printf("%s\n", util.CenterText(text, lineWidth))
	}
	fmt.Printf("\n")

	// ---- Middlewares ---------------------------------------------------------
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

			if req.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, req)
		})
	})

	registerRoutes(r, dbConn)

	// ---- Start Server --------------------------------------------------------
	srv := &http.Server{
		Addr:              ":" + PORT,
		Handler:           rateLimit(requestsPerMinute, r),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		logging.Fatal("HTTP server failed", "error", err)
	}
}

// registerRoutes adds every route of the HTTP API. Keep api/openapi-spec/openapi.yml in step (see webserver_test.go).
func registerRoutes(r *mux.Router, dbConn *sql.DB) {
	r.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, util.Cow())
	}).Methods(http.MethodGet, http.MethodOptions)

	handler.RegisterProductRoutes(r, dbConn)

	r.HandleFunc("/api/v1/joke", handler.GetDadJoke).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/api/v1/jokes", handler.GetJokes).Methods(http.MethodGet, http.MethodOptions)

	r.HandleFunc("/api/v1/scrape", handler.ManualScraping).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/api/v1/scrape/status", handler.ManualScrapingStatus).Methods(http.MethodGet, http.MethodOptions)

	r.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}).Methods(http.MethodGet, http.MethodOptions)

	r.HandleFunc("/api/docs", api.DocsHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/api/openapi.yml", api.SpecHandler).Methods(http.MethodGet, http.MethodOptions)
}

// requestsPerMinute is the rate limit per client IP.
const requestsPerMinute = 60

// rateLimit allows at most limit requests per client IP in a fixed one-minute window and answers 429 above it.
// /healthz is exempt, so Kubernetes probes are never rejected.
func rateLimit(limit int, next http.Handler) http.Handler {
	type window struct {
		start time.Time
		count int
	}
	windows := make(map[string]*window)
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			next.ServeHTTP(w, req)
			return
		}
		ip, _, err := net.SplitHostPort(req.RemoteAddr)
		if err != nil {
			slog.Error("client address not parsed", "remote_addr", req.RemoteAddr, "error", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		now := time.Now()
		mu.Lock()
		win, ok := windows[ip]
		if !ok || now.Sub(win.start) >= time.Minute {
			win = &window{start: now}
			windows[ip] = win
		}
		win.count++
		allowed := win.count <= limit
		mu.Unlock()

		if !allowed {
			slog.Warn("rate limit exceeded", "method", req.Method, "path", req.URL.Path, "ip", ip)
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, req)
	})
}
