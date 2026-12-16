package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

func CORS(allowedOrigins []string, next http.Handler) http.Handler {
	originSet := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			originSet[trimmed] = struct{}{}
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, ok := originSet[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type ipBucket struct {
	count       int
	windowStart time.Time
}

// RateLimit limits each client IP to maxRequests per window.
func RateLimit(maxRequests int, window time.Duration, next http.Handler) http.Handler {
	var (
		mu      sync.Mutex
		clients = make(map[string]*ipBucket)
	)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r)
		now := time.Now()

		mu.Lock()
		b, exists := clients[ip]
		if !exists || now.Sub(b.windowStart) > window {
			clients[ip] = &ipBucket{count: 1, windowStart: now}
			mu.Unlock()
			next.ServeHTTP(w, r)
			return
		}
		if b.count >= maxRequests {
			mu.Unlock()
			http.Error(w, `{"error":"Terlalu banyak permintaan. Silakan coba lagi nanti."}`, http.StatusTooManyRequests)
			return
		}
		b.count++
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}

func extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
