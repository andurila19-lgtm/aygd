package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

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
