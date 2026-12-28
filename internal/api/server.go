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
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/repopilot/repopilot/internal/analyzer"
	"github.com/repopilot/repopilot/internal/importer"
)

type stored struct {
	result  analyzer.Result
	source  string
	cleanup func()
}

type Server struct {
	root    string
	webDist string
	mu      sync.RWMutex
	items   map[string]stored
	sem     chan struct{}
}

func New(sourceRoot string) (*Server, error) {
	root, err := filepath.EvalSymlinks(sourceRoot)
	if err != nil {
		return nil, err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("source root must be a directory")
	}
	webDist, err := locateWebDist(os.Getenv("REPOPILOT_WEB_DIST"))
	if err != nil {
		return nil, err
	}
	return &Server{root: root, webDist: webDist, items: make(map[string]stored), sem: make(chan struct{}, 1)}, nil
}

func locateWebDist(configured string) (string, error) {
	dir := configured
	if dir == "" {
		dir = filepath.Join("apps", "web", "dist")
	}
	index := filepath.Join(dir, "index.html")
	info, err := os.Stat(index)
	if err != nil {
		if configured == "" && errors.Is(err, os.ErrNotExist) {
			return "", nil // API-only mode before the web app has been built.
		}
		return "", fmt.Errorf("web app unavailable at %s: %w", index, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("web app index is not a regular file: %s", index)
	}
	return filepath.Abs(dir)
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Get("/api/v1/health/live", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/api/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Post("/api/v1/analyses", s.create)
	r.Route("/api/v1/analyses", func(r chi.Router) {
		r.Post("/", s.create)
		r.Get("/{id}", s.get)
		r.Delete("/{id}", s.delete)
		r.Get("/{id}/graph", s.graph)
		r.Get("/{id}/files", s.files)
		r.Get("/{id}/files/*", s.source)
		r.Get("/{id}/onboarding", s.onboarding)
	})
	if webDist := s.webDist; webDist != "" {
		static := http.FileServer(http.Dir(webDist))
		r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
			if strings.HasPrefix(req.URL.Path, "/api/") {
				http.NotFound(w, req)
				return
			}
			clean := path.Clean(req.URL.Path)
			if clean != "/" {
				if info, err := os.Stat(filepath.Join(webDist, filepath.FromSlash(strings.TrimPrefix(clean, "/")))); err == nil && info.Mode().IsRegular() {
					static.ServeHTTP(w, req)
					return
				}
			}
			http.ServeFile(w, req, filepath.Join(webDist, "index.html"))
		})
	}
	return r
}

func (s *Server) sourcePath(relative string) (string, error) {
	return confinedDirectory(s.root, relative)
}

func confinedDirectory(root, relative string) (string, error) {
	if filepath.IsAbs(relative) || relative == "" {
		return "", errors.New("path must be relative")
	}
	joined := filepath.Clean(filepath.Join(root, filepath.FromSlash(relative)))
	path, err := filepath.EvalSymlinks(joined)
	if err != nil {
		return "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if path != joined {
		return "", errors.New("symlink directories are not supported")
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path outside configured source root")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", errors.New("path must be a directory")
	}
	return path, nil
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, r, http.StatusUnsupportedMediaType, "content_type", "application/json required")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		if origin != "http://"+r.Host && origin != "https://"+r.Host {
			fail(w, r, http.StatusForbidden, "origin", "cross-origin requests are not allowed")
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var body struct {
		Path  string `json:"path"`
		Scope string `json:"scope"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, r, http.StatusBadRequest, "invalid_json", "expected a JSON path")
		return
	}
	var path, repoKey, commit string
	var cleanup func()
	var err error
	if strings.HasPrefix(body.Path, "https://") {
		repoKey, err = importer.ValidateGitHubURL(body.Path)
		if err != nil {
			fail(w, r, http.StatusBadRequest, "invalid_url", err.Error())
			return
		}
	} else {
		if body.Scope != "" {
			fail(w, r, http.StatusBadRequest, "invalid_scope", "scope is only available for GitHub imports")
			return
		}
		path, err = s.sourcePath(body.Path)
		if err != nil {
			fail(w, r, http.StatusBadRequest, "invalid_path", err.Error())
			return
		}
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		fail(w, r, http.StatusTooManyRequests, "busy", "an analysis is already running")
		return
	}
	if repoKey != "" {
		path, commit, cleanup, err = importer.ClonePublicGitHub(r.Context(), body.Path)
		if err != nil {
			fail(w, r, http.StatusUnprocessableEntity, "import_failed", err.Error())
			return
		}
		if body.Scope != "" {
			path, err = confinedDirectory(path, body.Scope)
			if err != nil {
				cleanup()
				fail(w, r, http.StatusBadRequest, "invalid_scope", err.Error())
				return
			}
			repoKey += "#" + filepath.ToSlash(filepath.Clean(body.Scope))
		}
	}
	var result analyzer.Result
	if repoKey == "" {
		result, err = analyzer.Run(r.Context(), path)
	} else {
		result, err = analyzer.RunWithIdentity(r.Context(), path, repoKey, commit)
		result.GitCommitSHA = commit
	}
	if err != nil {
		if cleanup != nil {
			cleanup()
		}
		slog.Error("analysis failed", "error", err)
		fail(w, r, http.StatusUnprocessableEntity, "analysis_failed", err.Error())
		return
	}
	s.mu.Lock()
	if old, exists := s.items[result.Graph.AnalysisID]; exists && old.cleanup != nil {
		old.cleanup()
	}
	s.items[result.Graph.AnalysisID] = stored{result: result, source: path, cleanup: cleanup}
	s.mu.Unlock()
	jsonReply(w, http.StatusCreated, map[string]any{"id": result.Graph.AnalysisID, "snapshot_id": result.Graph.SnapshotID, "git_commit_sha": result.GitCommitSHA, "files": len(result.Files), "nodes": len(result.Graph.Nodes), "coverage": result.Coverage})
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s.mu.Lock()
	item, ok := s.items[id]
	if ok {
		delete(s.items, id)
	}
	s.mu.Unlock()
	if !ok {
		fail(w, r, http.StatusNotFound, "not_found", "analysis not found")
		return
	}
	if item.cleanup != nil {
		item.cleanup()
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) lookup(w http.ResponseWriter, r *http.Request) (stored, bool) {
	s.mu.RLock()
	item, ok := s.items[chi.URLParam(r, "id")]
	s.mu.RUnlock()
	if !ok {
		fail(w, r, http.StatusNotFound, "not_found", "analysis not found")
		return stored{}, false
	}
	return item, true
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w, r)
	if !ok {
		return
	}
	status := "complete"
	if !item.result.Coverage.Complete {
		status = "partial"
	}
	jsonReply(w, http.StatusOK, map[string]any{"id": item.result.Graph.AnalysisID, "snapshot_id": item.result.Graph.SnapshotID, "files": len(item.result.Files), "nodes": len(item.result.Graph.Nodes), "coverage": item.result.Coverage, "status": status})
}

func (s *Server) graph(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w, r)
	if !ok {
		return
	}
	jsonReply(w, http.StatusOK, item.result.Graph)
}

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w, r)
	if !ok {
		return
	}
	jsonReply(w, http.StatusOK, item.result.Files)
}

func (s *Server) source(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w, r)
	if !ok {
		return
	}
	rel := chi.URLParam(r, "*")
	var expected string
	for _, file := range item.result.Files {
		if file.Path == rel {
			expected = file.SHA256
			break
		}
	}
	if expected == "" {
		fail(w, r, http.StatusNotFound, "not_found", "file not in analysis")
		return
	}
	path := filepath.Join(item.source, filepath.FromSlash(rel))
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		fail(w, r, http.StatusConflict, "source_changed", "source file changed")
		return
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1_000_000 {
		fail(w, r, http.StatusConflict, "source_changed", "source file changed")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fail(w, r, http.StatusConflict, "source_changed", "source file changed")
		return
	}
	hash := sha256.Sum256(data)
	if hex.EncodeToString(hash[:]) != expected {
		fail(w, r, http.StatusConflict, "source_changed", "source file changed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}

func (s *Server) onboarding(w http.ResponseWriter, r *http.Request) {
	item, ok := s.lookup(w, r)
	if !ok {
		return
	}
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
	jsonReply(w, status, map[string]any{"error": map[string]string{"code": code, "message": message, "request_id": middleware.GetReqID(r.Context())}})
}

func Serve(ctx context.Context, address, sourceRoot string) error {
	s, err := New(sourceRoot)
	if err != nil {
		return err
	}
	server := &http.Server{Addr: address, Handler: s.Router(), ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); _ = server.Shutdown(context.Background()) }()
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
