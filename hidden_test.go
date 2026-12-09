package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCollectSkipsHidden(t *testing.T) {
	dir := t.TempDir()
	visible := filepath.Join(dir, "hook.json")
	hidden := filepath.Join(dir, ".payload.env")
	for _, path := range []string{visible, hidden} {
		if err := os.WriteFile(path, []byte("alpha beta\n"), 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
	}

	counter := NewCounter(4)
	results, err := collect(counter, dir, false)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(results) != 1 || results[0].Path != visible {
		t.Fatalf("collect returned %v, want only %s", results, visible)
	}

	all, err := collect(counter, dir, true)
	if err != nil {
		t.Fatalf("collect with hidden: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("collect with hidden returned %d files, want 2", len(all))
	}
}

func TestRunWithoutPaths(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run(nil, &stdout, &stderr); err == nil {
		t.Fatal("run with no paths returned a nil error")
	}
}
