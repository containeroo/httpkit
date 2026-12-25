package middleware

import (
	"net/http"
	"slices"
	"strings"
)

// Methods restricts requests to the explicitly allowed HTTP methods.
func Methods(methods ...string) Middleware {
	allowed := slices.Clone(methods)
	allow := strings.Join(allowed, ", ")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if slices.Contains(allowed, r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("Allow", allow)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		})
	}
}
