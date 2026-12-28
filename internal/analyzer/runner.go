package analyzer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Evidence struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

type Node struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Name     string   `json:"name"`
	Evidence Evidence `json:"evidence"`
}

type Edge struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type Graph struct {
	SchemaVersion string `json:"schema_version"`
	RepositoryID  string `json:"repository_id"`
	AnalysisID    string `json:"analysis_id"`
	SnapshotID    string `json:"snapshot_id"`
	Nodes         []Node `json:"nodes"`
	Edges         []Edge `json:"edges"`
}

type File struct {
	Path     string `json:"path"`
	Language string `json:"language"`
	Bytes    int    `json:"bytes"`
	SHA256   string `json:"sha256"`
}

type Coverage struct {
	Complete      bool   `json:"complete"`
	LimitReason   string `json:"limit_reason"`
	AnalyzedFiles int    `json:"analyzed_files"`
	AnalyzedBytes int    `json:"analyzed_bytes"`
}

type Result struct {
	Graph              Graph            `json:"graph"`
	Files              []File           `json:"files"`
	Skipped            []map[string]any `json:"skipped"`
	OnboardingMarkdown string           `json:"onboarding_markdown"`
	GitCommitSHA       string           `json:"git_commit_sha,omitempty"`
	Coverage           Coverage         `json:"coverage"`
}

func Run(ctx context.Context, source string) (Result, error) {
	return RunWithIdentity(ctx, source, "", "")
}

func RunWithIdentity(ctx context.Context, source, repositoryKey, snapshotRef string) (Result, error) {
	var result Result
	python := os.Getenv("REPOPILOT_PYTHON")
	if python == "" {
		for _, candidate := range []string{filepath.Join(".venv", "bin", "python"), filepath.Join(".venv", "Scripts", "python.exe")} {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				python = candidate
				break
			}
		}
		if python == "" {
			python = "python3"
		}
	}
	modulePath := os.Getenv("REPOPILOT_ANALYZER_PATH")
	if modulePath == "" {
		modulePath = filepath.Join("services", "analyzer")
	}
	if _, err := os.Stat(filepath.Join(modulePath, "repopilot", "__main__.py")); err != nil {
		return result, fmt.Errorf("analyzer module unavailable at %s: %w", modulePath, err)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	args := []string{"-m", "repopilot", "analyze", source}
	if repositoryKey != "" {
		args = append(args, "--repository-key", repositoryKey)
	}
	if snapshotRef != "" {
		args = append(args, "--snapshot-ref", snapshotRef)
	}
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Env = append(os.Environ(), "PYTHONPATH="+modulePath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return result, fmt.Errorf("analysis timed out")
		}
		return result, fmt.Errorf("analyzer failed: %s: %w", strings.TrimSpace(stderr.String()), err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return result, fmt.Errorf("invalid analyzer response: %w", err)
	}
	if result.Graph.SchemaVersion != "1.0.0" || result.Graph.AnalysisID == "" {
		return result, fmt.Errorf("unsupported analyzer result")
	}
	return result, nil
}
