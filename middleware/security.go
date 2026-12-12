package middleware

import (
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// securityHeader identifies a response header and its range in the flattened values.
type securityHeader struct {
	// name is the header map key.
	name string
	// start is the first value's offset.
	start int
	// end is the exclusive end of the values.
	end int
}

// SecurityHeaders adds a snapshot of the supplied response headers to every response.
func SecurityHeaders(headers http.Header) Middleware {
	fields := make([]securityHeader, 0, len(headers))
	var values []string
	for name, entries := range headers {
		start := len(values)
		values = append(values, entries...)
		fields = append(fields, securityHeader{name: name, start: start, end: len(values)})
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := w.Header()
			// Every response owns one backing array. Cap each slice at its end so
			// downstream appends cannot overwrite the following header's values.
			owned := slices.Clone(values)
			for _, field := range fields {
				if field.start == field.end {
					header[field.name] = nil
					continue
				}
				header[field.name] = owned[field.start:field.end:field.end]
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IsSafeMethod reports whether method is safe for cross-site requests.
func IsSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// IsCrossOriginWrite reports whether browser metadata identifies an unsafe request as external.
func IsCrossOriginWrite(r *http.Request) bool {
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))) {
	case "cross-site", "same-site":
		return true
	case "same-origin":
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return true
	}
	return !strings.EqualFold(parsed.Host, r.Host)
}

// RejectCrossOriginWrites blocks browser-originated unsafe requests.
func RejectCrossOriginWrites(logger *slog.Logger, reject func(http.ResponseWriter, *http.Request)) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if IsSafeMethod(r.Method) || !IsCrossOriginWrite(r) {
				next.ServeHTTP(w, r)
				return
			}
			logger.Warn("cross-site write rejected", "event", "cross_site_write_rejected", "method", r.Method, "path", r.URL.Path, "origin", r.Header.Get("Origin"), "sec_fetch_site", r.Header.Get("Sec-Fetch-Site"), "remote_addr", r.RemoteAddr)
			reject(w, r)
		})
	}
}
