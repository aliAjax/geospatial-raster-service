package http

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/georaster/internal/application"
	"example.com/georaster/internal/memory"
	"example.com/georaster/internal/objectstore"
)

func testServer() *Server {
	store := memory.NewStore()
	svc := application.New(memory.DatasetRepo{S: store}, memory.JobRepo{S: store}, memory.ArtifactRepo{S: store}, objectstore.New())
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(svc, logger, 32<<20)
}

func TestFailPreservesStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	fail(rec, 404, errors.New("missing"))
	if rec.Code != 404 {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestDatasetActionMissingReturns404(t *testing.T) {
	s := testServer()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/datasets/missing", nil)
	rec := httptest.NewRecorder()
	s.datasetAction(rec, req)
	if rec.Code != 404 {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestTimeoutReturnsServiceUnavailable(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(30 * time.Millisecond)
		w.WriteHeader(200)
	})
	rec := httptest.NewRecorder()
	timeout(slow, 5*time.Millisecond).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}
}
