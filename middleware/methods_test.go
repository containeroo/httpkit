package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMethods(t *testing.T) {
	t.Parallel()

	handler := Methods(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), http.MethodGet, http.MethodPost)

	t.Run("GET", func(t *testing.T) {
		t.Parallel()

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if w.Code != http.StatusNoContent {
			t.Fatalf("unexpected status: %d", w.Code)
		}
	})

	t.Run("POST", func(t *testing.T) {
		t.Parallel()

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", nil))

		if w.Code != http.StatusNoContent {
			t.Fatalf("unexpected status: %d", w.Code)
		}
	})

	t.Run("HEAD is not implicit", func(t *testing.T) {
		t.Parallel()

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/", nil))

		if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET, POST" {
			t.Fatalf("unexpected response: %d, %v", w.Code, w.Header())
		}
	})

	t.Run("DELETE", func(t *testing.T) {
		t.Parallel()

		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/", nil))

		if w.Code != http.StatusMethodNotAllowed || w.Body.String() != "Method not allowed\n" {
			t.Fatalf("unexpected response: %d, %s", w.Code, w.Body.String())
		}
	})

	t.Run("POST only", func(t *testing.T) {
		t.Parallel()

		handler := Methods(http.NotFoundHandler(), http.MethodPost)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "POST" {
			t.Fatalf("unexpected response: %d, %v", w.Code, w.Header())
		}
	})
}
