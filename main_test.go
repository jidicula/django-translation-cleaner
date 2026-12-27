package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTranslationComments(t *testing.T) {
	// Run the CLI in a subprocess because it calls os.Exit.
	if len(os.Args) == 3 && os.Args[2] == "clean-fixture" {
		os.Args = []string{"django-translation-cleaner", "."}
		main()
		return
	}

	dir := t.TempDir()
	const header = "# Catalog\nmsgid \"\"\nmsgstr \"\"\n\n"
	const removed = "#: templates/base.html:1\n#, fuzzy\nmsgctxt \"verb\"\nmsgid \"Unused\"\nmsgstr \"Alt\"\n\n"
	const kept = "#. Keep this\n#: templates/base.html:2\nmsgid \"Used\"\nmsgstr \"Neu\"\n\n"
	const trailer = "#~ msgid \"Obsolete\"\n#~ msgstr \"Old\"\n# Standalone\n"
	for name, data := range map[string]string{
		".gitignore": "",
		"views.py":   "gettext(\"Used\")\n",
		"django.po":  header + removed + kept + trailer,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestTranslationComments$", "clean-fixture")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected one unused translation: %v, %s", err, output)
	}
	got, err := os.ReadFile(filepath.Join(dir, "django.po"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != header+kept+trailer {
		t.Errorf("unexpected catalog:\n%s", got)
	}
}
