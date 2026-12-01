package httpapi

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
)

// codeRateLimited is the error code of a request refused by the rate limiter.
const codeRateLimited = "rate_limited"

// withRateLimit refuses requests over the client's budget. A nil limiter
// disables the check. GET, HEAD and OPTIONS use the read budget; every other
// method uses the stricter write budget. The client is identified by IP: the
// socket address, or the forwarded address when trustProxy is set.
func withRateLimit(next http.Handler, limiter *ratelimit.Limiter, trustProxy bool) http.Handler {
	if limiter == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		class := ratelimit.Write
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			class = ratelimit.Read
		}
		result := limiter.Allow(clientIP(r, trustProxy), class)
		if !result.Allowed {
			seconds := retryAfterSeconds(result.RetryAfter)
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeError(w, http.StatusTooManyRequests, codeRateLimited,
				fmt.Sprintf("Too many requests. Retry in %d s.", seconds), nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP returns the address that identifies the caller for rate limiting.
// Without trustProxy the socket address is used, so X-Forwarded-For cannot be
// spoofed. With trustProxy the proxy headers are read first: CF-Connecting-IP,
// then the first X-Forwarded-For entry. A missing or invalid header falls back
// to the socket address.
func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if ip := normalizeIP(r.Header.Get("CF-Connecting-IP")); ip != "" {
			return ip
		}
		if first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ","); first != "" {
			if ip := normalizeIP(first); ip != "" {
				return ip
			}
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		if ip := normalizeIP(host); ip != "" {
			return ip
		}
		return "unknown"
	}
	if ip := normalizeIP(r.RemoteAddr); ip != "" {
		return ip
	}
	return "unknown"
}

// normalizeIP returns the canonical form of raw, or an empty string when raw is
// not an IP address.
func normalizeIP(raw string) string {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return ""
	}
	return ip.String()
}

// retryAfterSeconds rounds a retry delay up to whole seconds, the unit of the
// Retry-After header. It never returns 0: a client asked to retry always waits
// at least a second.
func retryAfterSeconds(d time.Duration) int {
	if d <= 0 {
		return 1
	}
	seconds := int((d + time.Second - 1) / time.Second)
	if seconds < 1 {
		return 1
	}
	return seconds
}
