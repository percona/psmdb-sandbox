package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigurePaths(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "terraform"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "ansible"), 0755); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(t.TempDir(), "data")
	t.Setenv("UI_REPO_DIR", repo)
	t.Setenv("UI_DATA_DIR", data)

	if err := configurePaths(); err != nil {
		t.Fatal(err)
	}
	if terraformDir != filepath.Join(repo, "terraform") || ansibleDir != filepath.Join(repo, "ansible") {
		t.Fatalf("unexpected repository paths: %q, %q", terraformDir, ansibleDir)
	}
	if stateFile != filepath.Join(data, "environments.json") || settingsFile != filepath.Join(data, "settings.json") {
		t.Fatalf("unexpected data paths: %q, %q", stateFile, settingsFile)
	}
}

func TestConfigurePathsRequiresRepository(t *testing.T) {
	stubExecutableDir(t, t.TempDir())
	t.Setenv("UI_REPO_DIR", "")
	if err := configurePaths(); err == nil || !strings.Contains(err.Error(), "UI_REPO_DIR is required") {
		t.Fatalf("expected required repository error, got %v", err)
	}
}

func TestConfigurePathsUsesBundleDirectory(t *testing.T) {
	bundle := t.TempDir()
	for _, dir := range []string{"terraform", "ansible"} {
		if err := os.MkdirAll(filepath.Join(bundle, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	stubExecutableDir(t, bundle)
	t.Setenv("UI_REPO_DIR", "")
	t.Setenv("UI_DATA_DIR", "")

	if err := configurePaths(); err != nil {
		t.Fatal(err)
	}
	if repoDir != bundle || terraformDir != filepath.Join(bundle, "terraform") {
		t.Fatalf("unexpected repository paths: %q, %q", repoDir, terraformDir)
	}
	if stateFile != filepath.Join(bundle, "data", "environments.json") {
		t.Fatalf("data should default to the bundle directory, got %q", stateFile)
	}
}

func TestConfigurePathsPrefersRepositoryVariable(t *testing.T) {
	bundle := t.TempDir()
	repo := t.TempDir()
	for _, root := range []string{bundle, repo} {
		for _, dir := range []string{"terraform", "ansible"} {
			if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
				t.Fatal(err)
			}
		}
	}
	stubExecutableDir(t, bundle)
	t.Setenv("UI_REPO_DIR", repo)
	t.Setenv("UI_DATA_DIR", filepath.Join(t.TempDir(), "data"))

	if err := configurePaths(); err != nil {
		t.Fatal(err)
	}
	if repoDir != repo {
		t.Fatalf("UI_REPO_DIR should win over the bundle directory, got %q", repoDir)
	}
}

func stubExecutableDir(t *testing.T, dir string) {
	t.Helper()
	orig := executableDir
	executableDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { executableDir = orig })
}

func TestEmbeddedStaticAssets(t *testing.T) {
	if _, err := uiAssets.ReadFile("static/style.css"); err != nil {
		t.Fatal(err)
	}
}
