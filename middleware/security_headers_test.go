package middleware

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSecurityHeadersIsolation(t *testing.T) {
	t.Parallel()
	headers := http.Header{
		"X-First":  {"one", "two"},
		"X-Second": {"three"},
		"X-Empty":  {},
	}
	middleware := SecurityHeaders(headers)
	headers["X-First"][0] = "changed configuration"
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !reflect.DeepEqual(w.Header()["X-First"], []string{"one", "two"}) {
			t.Errorf("unexpected first header: %v", w.Header()["X-First"])
		}
		w.Header()["X-First"][0] = "response only"
		w.Header().Add("X-First", "appended")
		if got := w.Header().Get("X-Second"); got != "three" {
			t.Errorf("append corrupted adjacent header: %s", got)
		}
		if v, ok := w.Header()["X-Empty"]; !ok || v != nil {
			t.Errorf("empty header must retain its nil value: %v", v)
		}
	}))
	for range 8 {
		t.Run("concurrent response", func(t *testing.T) {
			t.Parallel()
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
		})
	}
}

// headerResponse captures middleware allocations without allocating an HTTP recorder per request.
type headerResponse struct{ headers http.Header }

// Header returns the response-local header map.
func (w *headerResponse) Header() http.Header { return w.headers }

// Write discards the benchmark response body.
func (*headerResponse) Write(p []byte) (int, error) { return len(p), nil }

// WriteHeader discards the benchmark status.
func (*headerResponse) WriteHeader(int) {}

func BenchmarkSecurityHeaders(b *testing.B) {
	headers := http.Header{
		"Content-Security-Policy": {"default-src 'none'"},
		"X-Content-Type-Options":  {"nosniff"},
		"Referrer-Policy":         {"same-origin"},
		"X-Frame-Options":         {"DENY"},
		"Cache-Control":           {"no-store"},
	}
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	b.Run("per-header-copy", func(b *testing.B) {
		w := &headerResponse{headers: make(http.Header, len(headers))}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			for name, values := range headers {
				w.Header()[name] = append([]string(nil), values...)
			}
			next.ServeHTTP(w, r)
		}
	})
	b.Run("response-local-copy", func(b *testing.B) {
		w := &headerResponse{headers: make(http.Header, len(headers))}
		handler := SecurityHeaders(headers)(next)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			handler.ServeHTTP(w, r)
		}
	})
}
