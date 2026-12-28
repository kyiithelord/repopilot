package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/repopilot/repopilot/internal/analyzer"
	"github.com/repopilot/repopilot/internal/api"
	"github.com/repopilot/repopilot/internal/importer"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "repopilot", Short: "Local-first repository intelligence"}
	var output string
	var noAI bool
	analyzeCmd := &cobra.Command{Use: "analyze PATH", Args: cobra.ExactArgs(1), Short: "Analyze local source code", RunE: func(cmd *cobra.Command, args []string) error {
		result, err := runInput(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if output != "" {
			return os.WriteFile(output, data, 0600)
		}
		_, err = os.Stdout.Write(data)
		return err
	}}
	analyzeCmd.Flags().StringVarP(&output, "output", "o", "", "Write JSON to file")
	analyzeCmd.Flags().BoolVar(&noAI, "no-ai", true, "Static analysis only (AI is not yet integrated)")
	_ = noAI
	root.AddCommand(analyzeCmd)
	docsCmd := &cobra.Command{Use: "docs PATH", Args: cobra.ExactArgs(1), Short: "Generate evidence-backed onboarding Markdown", RunE: func(cmd *cobra.Command, args []string) error {
		result, err := runInput(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(os.Stdout, result.OnboardingMarkdown)
		return err
	}}
	root.AddCommand(docsCmd)
	var healthURL string
	doctorCmd := &cobra.Command{Use: "doctor", Short: "Check the local API health", RunE: func(cmd *cobra.Command, args []string) error {
		client := http.Client{Timeout: 3 * time.Second}
		request, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, healthURL, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("API returned %s", response.Status)
		}
		fmt.Fprintln(os.Stdout, "RepoPilot API: healthy")
		return nil
	}}
	doctorCmd.Flags().StringVar(&healthURL, "url", "http://127.0.0.1:3000/api/v1/health/live", "API health URL")
	root.AddCommand(doctorCmd)
	var addr, sourceRoot string
	serveCmd := &cobra.Command{Use: "serve", Short: "Serve the local analysis API", RunE: func(cmd *cobra.Command, args []string) error {
		root, err := filepath.Abs(sourceRoot)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "RepoPilot API listening on %s (source root %s)\n", addr, root)
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return api.Serve(ctx, addr, root)
	}}
	serveCmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "Listen address")
	serveCmd.Flags().StringVar(&sourceRoot, "source-root", ".", "Only analyze paths inside this directory")
	root.AddCommand(serveCmd)
	if err := root.ExecuteContext(context.Background()); err != nil {
		os.Exit(1)
	}
}

func runInput(ctx context.Context, input string) (analyzer.Result, error) {
	if !strings.HasPrefix(input, "https://") && !strings.Contains(input, "://") {
		return analyzer.Run(ctx, input)
	}
	source, sha, cleanup, err := importer.ClonePublicGitHub(ctx, input)
	if err != nil {
		return analyzer.Result{}, err
	}
	defer cleanup()
	key, _ := importer.ValidateGitHubURL(input)
	result, err := analyzer.RunWithIdentity(ctx, source, key, sha)
	result.GitCommitSHA = sha
	return result, err
}
