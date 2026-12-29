package httpapi

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Generous, because everyone at the court may share one Wi-Fi address.
const perMinute = 300

type limiter struct {
	mu     sync.Mutex
	window time.Time
	count  map[string]int
}

func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if w := now.Truncate(time.Minute); !w.Equal(l.window) {
		l.window, l.count = w, map[string]int{}
	}
	l.count[key]++
	return l.count[key] <= perMinute
}

// clientIP trusts X-Forwarded-For only behind a proxy that appends to it.
func clientIP(r *http.Request, trustProxy bool) string {
	if f := r.Header.Get("X-Forwarded-For"); trustProxy && f != "" {
		parts := strings.Split(f, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Protect adds headers, rate limiting, a cross-site check and static files.
func Protect(api http.Handler, staticDir string, trustProxy bool) http.Handler {
	l := &limiter{}
	files := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if staticDir == "" {
				http.NotFound(w, r)
				return
			}
			files.ServeHTTP(w, r)
			return
		}
		limited := r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/api/auth/")
		if limited && !l.allow(clientIP(r, trustProxy), time.Now()) {
			http.Error(w, "กดถี่เกินไป รอสักครู่", http.StatusTooManyRequests)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		api.ServeHTTP(w, r)
	})
}
