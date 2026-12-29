package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIgnoreRules(t *testing.T) {
	outside := t.TempDir()
	repo := filepath.Join(outside, "repo")
	app := filepath.Join(repo, "app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(app, "views.py")
	template := filepath.Join(app, "views.html")
	catalog := filepath.Join(app, "messages.po")
	files := []string{source, template, catalog, filepath.Join(app, ".venv", "lib.py")}
	check := func(want ...string) {
		t.Helper()
		rules, err := loadIgnoreRules(app)
		if err != nil {
			t.Fatal(err)
		}
		if got := cleanIgnoredPaths(files, rules); !slices.Equal(got, want) {
			t.Fatalf("tracked files = %v, want %v", got, want)
		}
	}

	// No .gitignore in the repo: keep all but the virtual environment.
	if err := os.WriteFile(filepath.Join(outside, ".gitignore"), []byte("*.py\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check(source, template, catalog)

	// Anchored patterns are relative to the directory containing .gitignore.
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("/app/views.py\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check(template, catalog)

	if err := os.WriteFile(filepath.Join(app, ".gitignore"), []byte("/messages.po\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check(source, template)
}

func TestIgnoreRulesReadError(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".gitignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := loadIgnoreRules(root); err == nil {
		t.Fatal("expected an error reading a directory as .gitignore")
	}
}
