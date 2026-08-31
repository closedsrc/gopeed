package main

import (
	"os"
	"path/filepath"
	"testing"
)

func touch(t *testing.T, p string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFindUIExe(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	daemonDir := filepath.Join(appDir, "storage")
	if err := os.MkdirAll(daemonDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Portable layout: daemon in <appDir>\storage, gopeed.exe one level up.
	parentUI := touch(t, filepath.Join(appDir, uiExeName))
	if got := findUIExe("", "", daemonDir); got != parentUI {
		t.Errorf("parent-dir lookup: got %q, want %q", got, parentUI)
	}

	// An explicit --ui-exe path wins over convention.
	flagUI := touch(t, filepath.Join(root, "elsewhere", uiExeName))
	if got := findUIExe(flagUI, "", daemonDir); got != flagUI {
		t.Errorf("flag path: got %q, want %q", got, flagUI)
	}

	// A remembered path is used when no flag is given.
	storedUI := touch(t, filepath.Join(root, "remembered", uiExeName))
	if got := findUIExe("", storedUI, daemonDir); got != storedUI {
		t.Errorf("remembered path: got %q, want %q", got, storedUI)
	}

	// Non-existent paths are skipped rather than returned.
	missing := filepath.Join(root, "nope", uiExeName)
	if got := findUIExe(missing, "", daemonDir); got != parentUI {
		t.Errorf("missing flag path should fall through: got %q, want %q", got, parentUI)
	}

	// Nothing anywhere -> empty, so callers can report instead of spawning junk.
	empty := filepath.Join(root, "bare")
	if err := os.MkdirAll(empty, 0755); err != nil {
		t.Fatal(err)
	}
	if got := findUIExe("", "", empty); got != "" {
		t.Errorf("no candidates: got %q, want empty", got)
	}
}
