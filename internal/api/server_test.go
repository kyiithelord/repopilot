package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourcePathRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	s, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.sourcePath("../outside"); err == nil {
		t.Fatal("parent escape accepted")
	}
	if _, err := s.sourcePath("/etc"); err == nil {
		t.Fatal("absolute path accepted")
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.sourcePath("link"); err == nil {
		t.Fatal("symlink escape accepted")
	}
	if err := os.Mkdir(filepath.Join(root, "module"), 0700); err != nil {
		t.Fatal(err)
	}
	if path, err := s.sourcePath("module"); err != nil || path != filepath.Join(root, "module") {
		t.Fatalf("valid subfolder failed: %s, %v", path, err)
	}
	if _, err := confinedDirectory(filepath.Join(root, "module"), ".."); err == nil {
		t.Fatal("subfolder scope escaped its root")
	}
}

func TestAPIRejectsCrossOriginAndInvalidContentType(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		contentType, origin string
		status              int
	}{
		{"text/plain", "", http.StatusUnsupportedMediaType},
		{"application/json", "https://evil.example", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/analyses", strings.NewReader(`{"path":"."}`))
		req.Header.Set("Content-Type", tc.contentType)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		response := httptest.NewRecorder()
		s.Router().ServeHTTP(response, req)
		if response.Code != tc.status {
			t.Fatalf("got %d, expected %d: %s", response.Code, tc.status, response.Body.String())
		}
	}
}

func TestLocateWebDist(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "dist")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>"), 0600); err != nil {
		t.Fatal(err)
	}
	found, err := locateWebDist(dir)
	if err != nil {
		t.Fatal(err)
	}
	if found != dir {
		t.Fatalf("found %q, want %q", found, dir)
	}
	if _, err := locateWebDist(filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing configured web build accepted")
	}
}
