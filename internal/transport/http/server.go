package http

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"example.com/georaster/internal/application"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
	"example.com/georaster/internal/repository"
	codes "example.com/georaster/pkg/errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	svc        *application.Service
	logger     *slog.Logger
	maxBody    int64
	maxTimeout time.Duration
}

const defaultRequestTimeout = 30 * time.Second

func New(s *application.Service, l *slog.Logger, maxBody int64) *Server {
	return &Server{svc: s, logger: l, maxBody: maxBody, maxTimeout: defaultRequestTimeout}
}
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/healthz", s.health)
	m.HandleFunc("/readyz", s.health)
	m.HandleFunc("/debug/pprof/", s.pprof)
	m.HandleFunc("/api/v1/datasets", s.datasets)
	m.HandleFunc("/api/v1/datasets/", s.datasetAction)
	m.HandleFunc("/api/v1/crs", s.crs)
	m.HandleFunc("/api/v1/jobs", s.jobs)
	m.HandleFunc("/api/v1/jobs/", s.jobAction)
	m.HandleFunc("/api/v1/geometry/validate", s.geometry)
	return timeout(securityHeaders(requestID(logging(m, s.logger))), s.maxTimeout)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (s *Server) pprof(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/debug/pprof/" {
		http.NotFound(w, r)
		return
	}
	write(w, 200, map[string]string{"endpoints": "pprof disabled in minimal build"})
}
func (s *Server) datasets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var d raster.Dataset
		if err := decode(r, &d, s.maxBody); err != nil {
			fail(w, 400, err)
			return
		}
		if d.ID == "" {
			d.ID = raster.DatasetID(newID())
		}
		if err := s.svc.CreateDataset(r.Context(), d); err != nil {
			fail(w, 400, err)
			return
		}
		write(w, 201, d)
	case http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		v, c, e := s.svc.Datasets.List(r.Context(), limit, r.URL.Query().Get("cursor"))
		if e != nil {
			fail(w, http.StatusInternalServerError, e)
			return
		}
		write(w, 200, map[string]any{"items": v, "nextCursor": c})
	default:
		method(w)
	}
}
func (s *Server) datasetAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}
	id := raster.DatasetID(parts[3])
	if len(parts) == 4 && r.Method == http.MethodGet {
		d, e := s.svc.Datasets.Get(r.Context(), id)
		if e != nil {
			fail(w, http.StatusNotFound, e)
			return
		}
		write(w, 200, d)
		return
	}
	if len(parts) == 5 && parts[4] == "inspect" && r.Method == http.MethodPost {
		var req struct {
			ObjectKey string `json:"objectKey"`
		}
		if err := decode(r, &req, s.maxBody); err != nil {
			fail(w, 400, err)
			return
		}
		v, e := s.svc.Inspect(r.Context(), req.ObjectKey)
		if e != nil {
			fail(w, 400, e)
			return
		}
		write(w, 200, v)
		return
	}
	http.NotFound(w, r)
}
func (s *Server) crs(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		items := []any{}
		for _, d := range []string{"EPSG:4326", "EPSG:3857"} {
			items = append(items, crsDef(d))
		}
		write(w, 200, map[string]any{"items": items})
		return
	}
	if r.Method == http.MethodPost {
		var q struct {
			Source, Target string
			X, Y           float64
		}
		if err := decode(r, &q, s.maxBody); err != nil {
			fail(w, 400, err)
			return
		}
		v, e := s.svc.Project(q.Source, q.Target, q.X, q.Y)
		if e != nil {
			fail(w, 400, e)
			return
		}
		write(w, 200, v)
		return
	}
	method(w)
}
func crsDef(c string) map[string]string { return map[string]string{"code": c} }
func (s *Server) jobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var j job.Job
		if err := decode(r, &j, s.maxBody); err != nil {
			fail(w, 400, err)
			return
		}
		if j.ID == "" {
			j.ID = raster.JobID(newID())
		}
		if err := s.svc.CreateJob(r.Context(), j); err != nil {
			fail(w, 400, err)
			return
		}
		created, _ := s.svc.Jobs.Get(r.Context(), j.ID)
		write(w, 201, created)
	case http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		v, c, e := s.svc.Jobs.List(r.Context(), limit, r.URL.Query().Get("cursor"))
		if e != nil {
			fail(w, http.StatusInternalServerError, e)
			return
		}
		write(w, 200, map[string]any{"items": v, "nextCursor": c})
	default:
		method(w)
	}
}
func (s *Server) jobAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}
	id := raster.JobID(parts[3])
	if len(parts) == 4 && r.Method == http.MethodGet {
		j, e := s.svc.Jobs.Get(r.Context(), id)
		if e != nil {
			fail(w, 404, e)
			return
		}
		write(w, 200, j)
		return
	}
	if len(parts) == 5 && r.Method == http.MethodPost {
		var e error
		switch parts[4] {
		case "start":
			e = s.svc.StartJob(r.Context(), id)
		case "cancel":
			e = s.svc.CancelJob(r.Context(), id)
		default:
			http.NotFound(w, r)
			return
		}
		if e != nil {
			fail(w, 409, e)
			return
		}
		j, _ := s.svc.Jobs.Get(r.Context(), id)
		write(w, 200, j)
		return
	}
	http.NotFound(w, r)
}
func (s *Server) geometry(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if err := decode(r, &raw, s.maxBody); err != nil {
		fail(w, 400, err)
		return
	}
	v, e := s.svc.ValidateGeometry(raw)
	if e != nil {
		fail(w, 400, e)
		return
	}
	write(w, 200, v)
}
func decode(r *http.Request, v any, max int64) error {
	r.Body = http.MaxBytesReader(nil, r.Body, max)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, e error) {
	if e == nil {
		write(w, status, map[string]any{"error": map[string]string{"code": strconv.Itoa(status), "message": "error"}})
		return
	}
	status = mapErrorStatus(status, e)
	write(w, status, map[string]any{"error": map[string]string{"code": strconv.Itoa(status), "message": e.Error()}})
}
func mapErrorStatus(fallback int, e error) int {
	if e == nil {
		return fallback
	}
	var cerr *codes.Error
	if errors.As(e, &cerr) {
		switch cerr.Code {
		case codes.BadRequest:
			return http.StatusBadRequest
		case codes.NotFound:
			return http.StatusNotFound
		case codes.Conflict:
			return http.StatusConflict
		case codes.Unavailable:
			return http.StatusServiceUnavailable
		case codes.Internal:
			return http.StatusInternalServerError
		}
	}
	if errors.Is(e, raster.ErrDatasetMissing) || errors.Is(e, repository.ErrJobNotFound) {
		return http.StatusNotFound
	}
	return fallback
}
func method(w http.ResponseWriter) { fail(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed")) }
func logging(next http.Handler, l *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		l.Info("http request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newID()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}
func newID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

var _ = errors.Is
var _ = io.EOF
