package importer

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var githubPath = regexp.MustCompile(`^/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(?:\.git)?/?$`)
var commitSHA = regexp.MustCompile(`^[a-f0-9]{40,64}$`)

// ValidateGitHubURL admits only public HTTPS GitHub repository URLs.
func ValidateGitHubURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" ||
		strings.Contains(raw, "%") || !githubPath.MatchString(u.Path) {
		return "", fmt.Errorf("expected https://github.com/owner/repository")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
	if owner == "." || owner == ".." || repo == "." || repo == ".." || repo == "" {
		return "", fmt.Errorf("invalid GitHub repository path")
	}
	return "https://github.com/" + owner + "/" + repo + ".git", nil
}

// ClonePublicGitHub checks out a shallow snapshot with hooks and redirects disabled.
// The caller owns cleanup and must never run code from the returned directory.
func ClonePublicGitHub(ctx context.Context, raw string) (source, sha string, cleanup func(), err error) {
	normalized, err := ValidateGitHubURL(raw)
	if err != nil {
		return "", "", nil, err
	}
	base, err := os.MkdirTemp("", "repopilot-github-")
	if err != nil {
		return "", "", nil, err
	}
	cleanup = func() { _ = os.RemoveAll(base) }
	source = filepath.Join(base, "source")
	hooksDir := filepath.Join(base, "empty-hooks")
	if err = os.Mkdir(hooksDir, 0700); err != nil {
		cleanup()
		return "", "", nil, err
	}
	configPath := filepath.Join(base, "empty-gitconfig")
	if err = os.WriteFile(configPath, nil, 0600); err != nil {
		cleanup()
		return "", "", nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	gitEnv := append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+configPath, "GIT_TERMINAL_PROMPT=0")
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Env = gitEnv
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			return "", fmt.Errorf("git import failed: %s: %w", strings.TrimSpace(string(out)), runErr)
		}
		return strings.TrimSpace(string(out)), nil
	}
	baseFlags := []string{"-c", "core.hooksPath=" + hooksDir, "-c", "protocol.file.allow=never", "-c", "protocol.ext.allow=never", "-c", "http.followRedirects=false", "-c", "submodule.recurse=false"}
	args := append(append([]string{}, baseFlags...), "clone", "--depth=1", "--filter=blob:none", "--single-branch", "--no-checkout", normalized, source)
	if _, err = git(args...); err != nil {
		cleanup()
		return "", "", nil, err
	}
	args = append(append([]string{}, baseFlags...), "-C", source, "rev-parse", "HEAD")
	sha, err = git(args...)
	if err != nil || !commitSHA.MatchString(sha) {
		cleanup()
		return "", "", nil, fmt.Errorf("could not identify immutable Git commit")
	}
	args = append(append([]string{}, baseFlags...), "-C", source, "checkout", "--detach", sha)
	if _, err = git(args...); err != nil {
		cleanup()
		return "", "", nil, err
	}
	return source, sha, cleanup, nil
}
