package middleware

import (
	"net/http"
	"slices"
	"strings"
)

// Methods restricts a handler to the explicitly allowed HTTP methods.
func Methods(next http.Handler, methods ...string) http.Handler {
	allowed := slices.Clone(methods)
	allow := strings.Join(allowed, ", ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(allowed, r.Method) {
			w.Header().Set("Allow", allow)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(w, r)
	})
}
