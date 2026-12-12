package response

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestWriterFinalStatus(t *testing.T) {
	t.Parallel()
	t.Run("switching protocols commits the response", func(t *testing.T) {
		t.Parallel()
		recorder := httptest.NewRecorder()
		writer := NewRequestWriter(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		writer.WriteHeader(http.StatusSwitchingProtocols)
		writer.WriteHeader(http.StatusInternalServerError)
		if writer.Status != http.StatusSwitchingProtocols || recorder.Code != http.StatusSwitchingProtocols {
			t.Fatalf("expected status 101, got tracked %d and recorded %d", writer.Status, recorder.Code)
		}
	})
	t.Run("early hints do not commit the response", func(t *testing.T) {
		t.Parallel()
		writer := NewRequestWriter(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
		writer.WriteHeader(http.StatusEarlyHints)
		if writer.Status != 0 {
			t.Fatalf("informational response committed status %d", writer.Status)
		}
		writer.WriteHeader(http.StatusNoContent)
		if writer.Status != http.StatusNoContent {
			t.Fatalf("expected status 204, got %d", writer.Status)
		}
	})
	t.Run("flush commits implicit success", func(t *testing.T) {
		t.Parallel()
		recorder := httptest.NewRecorder()
		writer := NewRequestWriter(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if err := http.NewResponseController(writer).Flush(); err != nil {
			t.Fatal(err)
		}
		if writer.Status != http.StatusOK || !recorder.Flushed {
			t.Fatalf("expected a flushed 200 response, got status %d", writer.Status)
		}
	})
}
