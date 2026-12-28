package importer

import "testing"

func TestValidateGitHubURL(t *testing.T) {
	valid := []string{"https://github.com/owner/repo", "https://github.com/owner/repo.git", "https://github.com/owner/repo/"}
	for _, raw := range valid {
		if _, err := ValidateGitHubURL(raw); err != nil {
			t.Fatalf("valid URL %q rejected: %v", raw, err)
		}
	}
	invalid := []string{
		"http://github.com/owner/repo", "https://github.com.evil.test/owner/repo",
		"https://user:token@github.com/owner/repo", "https://github.com:443/owner/repo",
		"https://github.com/owner/repo?ref=main", "https://github.com/owner/repo/tree/main",
		"https://github.com/%2e%2e/repo", "file:///tmp/repo", "https://127.0.0.1/owner/repo",
	}
	for _, raw := range invalid {
		if _, err := ValidateGitHubURL(raw); err == nil {
			t.Fatalf("unsafe URL %q accepted", raw)
		}
	}
}
