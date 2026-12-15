package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

func AccessLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the ResponseWriter to capture the status code
		ww := &responseWriterWrapper{ResponseWriter: w, statusCode: http.StatusOK}

		// Run the next handler
		next.ServeHTTP(ww, r)

		// Measure the duration
		duration := time.Since(start)

		// Client IP: X-Forwarded-For first, in case a proxy is in front
		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" {
			ip = r.RemoteAddr
			if host, _, err := net.SplitHostPort(ip); err == nil {
				ip = host
			}
		} else {
			// X-Forwarded-For can hold several IPs: "client, proxy1, proxy2"
			ip = strings.Split(ip, ",")[0]
		}

		// User-Agent Header
		ua := r.Header.Get("User-Agent")

		// Probe requests are frequent; they are logged at debug level only.
		level := slog.LevelInfo
		if r.URL.Path == "/healthz" {
			level = slog.LevelDebug
		}
		slog.Log(r.Context(), level, "http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.statusCode,
			"duration", duration.Round(time.Microsecond),
			"ip", ip,
			"user_agent", ua)
	})
}

// responseWriterWrapper records the status code
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriterWrapper) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}
