package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/repopilot/repopilot/internal/analyzer"
)

type stored struct {
	result analyzer.Result
	source string
}

type Server struct {
	root string
	mu sync.RWMutex
	items map[string]stored
	sem chan struct{}
}

func New(sourceRoot string) (*Server, error) {
	root, err := filepath.EvalSymlinks(sourceRoot)
	if err != nil { return nil, err }
	root, err = filepath.Abs(root)
	if err != nil { return nil, err }
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() { return nil, fmt.Errorf("source root must be a directory") }
	return &Server{root: root, items: make(map[string]stored), sem: make(chan struct{}, 1)}, nil
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Get("/api/v1/health/live", func(w http.ResponseWriter, r *http.Request) { jsonReply(w, http.StatusOK, map[string]string{"status":"ok"}) })
	r.Get("/api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) { jsonReply(w, http.StatusOK, map[string]string{"status":"ok"}) })
	r.Route("/api/v1/analyses", func(r chi.Router) {
		r.Post("/", s.create)
		r.Get("/{id}", s.get)
		r.Get("/{id}/graph", s.graph)
		r.Get("/{id}/files", s.files)
		r.Get("/{id}/files/*", s.source)
		r.Get("/{id}/onboarding", s.onboarding)
	})
	return r
}

func (s *Server) sourcePath(relative string) (string, error) {
	if filepath.IsAbs(relative) || relative == "" { return "", errors.New("path must be relative") }
	path, err := filepath.EvalSymlinks(filepath.Join(s.root, filepath.FromSlash(relative)))
	if err != nil { return "", err }
	path, err = filepath.Abs(path)
	if err != nil { return "", err }
	rel, err := filepath.Rel(s.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path outside configured source root")
	}
	return path, nil
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var body struct { Path string `json:"path"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { fail(w, r, http.StatusBadRequest, "invalid_json", "expected a JSON path"); return }
	path, err := s.sourcePath(body.Path)
	if err != nil { fail(w, r, http.StatusBadRequest, "invalid_path", err.Error()); return }
	select { case s.sem <- struct{}{}: defer func(){ <-s.sem }()
	default: fail(w, r, http.StatusTooManyRequests, "busy", "an analysis is already running"); return }
	result, err := analyzer.Run(r.Context(), path)
	if err != nil { slog.Error("analysis failed", "error", err); fail(w, r, http.StatusUnprocessableEntity, "analysis_failed", err.Error()); return }
	s.mu.Lock()
	s.items[result.Graph.AnalysisID] = stored{result: result, source: path}
	s.mu.Unlock()
	jsonReply(w, http.StatusCreated, map[string]any{"id":result.Graph.AnalysisID, "snapshot_id":result.Graph.SnapshotID, "files":len(result.Files), "nodes":len(result.Graph.Nodes)})
}

func (s *Server) lookup(w http.ResponseWriter, r *http.Request) (stored, bool) {
	s.mu.RLock()
	item, ok := s.items[chi.URLParam(r, "id")]
	s.mu.RUnlock()
	if !ok { fail(w, r, http.StatusNotFound, "not_found", "analysis not found"); return stored{}, false }
	return item, true
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w,r); if !ok { return }
	jsonReply(w, http.StatusOK, map[string]any{"id":item.result.Graph.AnalysisID, "snapshot_id":item.result.Graph.SnapshotID, "files":len(item.result.Files), "nodes":len(item.result.Graph.Nodes), "status":"complete"})
}

func (s *Server) graph(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w,r); if !ok { return }; jsonReply(w, http.StatusOK, item.result.Graph)
}

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w,r); if !ok { return }; jsonReply(w, http.StatusOK, item.result.Files)
}

func (s *Server) source(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w,r); if !ok { return }
	rel := chi.URLParam(r, "*")
	var expected string
	for _, file := range item.result.Files { if file.Path == rel { expected = file.SHA256; break } }
	if expected == "" { fail(w,r,http.StatusNotFound,"not_found","file not in analysis"); return }
	path := filepath.Join(item.source, filepath.FromSlash(rel))
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path { fail(w,r,http.StatusConflict,"source_changed","source file changed"); return }
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1_000_000 { fail(w,r,http.StatusConflict,"source_changed","source file changed"); return }
	data, err := os.ReadFile(path)
	if err != nil { fail(w,r,http.StatusConflict,"source_changed","source file changed"); return }
	hash := sha256.Sum256(data)
	if hex.EncodeToString(hash[:]) != expected { fail(w,r,http.StatusConflict,"source_changed","source file changed"); return }
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}

func (s *Server) onboarding(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w,r); if !ok { return }
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = io.WriteString(w, item.result.OnboardingMarkdown)
}

func jsonReply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	jsonReply(w, status, map[string]any{"error":map[string]string{"code":code,"message":message,"request_id":middleware.GetReqID(r.Context())}})
}

func Serve(ctx context.Context, address, sourceRoot string) error {
	s, err := New(sourceRoot)
	if err != nil { return err }
	server := &http.Server{Addr: address, Handler: s.Router(), ReadHeaderTimeout: 5_000_000_000}
	go func(){ <-ctx.Done(); _ = server.Shutdown(context.Background()) }()
	return server.ListenAndServe()
}
