package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountLine(t *testing.T) {
	counter := NewCounter(4)
	cases := []struct {
		name string
		line string
		want int
	}{
		{"empty", "", 0},
		{"spaces", "  \t ", 0},
		{"short word", "hi", 1},
		{"eight letters", "abcdefgh", 2},
		{"two words", "alpha beta", 3},
		{"punctuation", "{}", 2},
		{"mixed", `{"a": 1}`, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := counter.CountLine([]byte(tc.line)); got != tc.want {
				t.Fatalf("CountLine(%q) = %d, want %d", tc.line, got, tc.want)
			}
		})
	}
}

func TestNewCounterFallsBack(t *testing.T) {
	if got := NewCounter(0).BytesPerToken; got != DefaultBytesPerToken {
		t.Fatalf("NewCounter(0).BytesPerToken = %d, want %d", got, DefaultBytesPerToken)
	}
}

func TestCountReader(t *testing.T) {
	src := "alpha beta\n{}\n"
	res, err := NewCounter(4).CountReader("hook.json", strings.NewReader(src))
	if err != nil {
		t.Fatalf("CountReader: %v", err)
	}
	if res.Path != "hook.json" {
		t.Errorf("Path = %q, want hook.json", res.Path)
	}
	if res.Bytes != int64(len(src)) {
		t.Errorf("Bytes = %d, want %d", res.Bytes, len(src))
	}
	if res.Lines != 2 {
		t.Errorf("Lines = %d, want 2", res.Lines)
	}
	if res.Tokens != 5 {
		t.Errorf("Tokens = %d, want 5", res.Tokens)
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	payload := []byte(`{"event": "push"}` + "\n")
	if err := os.WriteFile(filepath.Join(dir, "hook.json"), payload, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"--json", dir}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v (stderr: %s)", err, stderr.String())
	}

	var report Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if report.Total.Files != 1 {
		t.Fatalf("Total.Files = %d, want 1", report.Total.Files)
	}
	if report.Total.Lines != 1 {
		t.Errorf("Total.Lines = %d, want 1", report.Total.Lines)
	}
	if report.Total.Bytes != int64(len(payload)) {
		t.Errorf("Total.Bytes = %d, want %d", report.Total.Bytes, len(payload))
	}
	if report.Total.Tokens == 0 {
		t.Error("Total.Tokens = 0, want a positive estimate")
	}
}

func TestRunNeedsPaths(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run(nil, &stdout, &stderr); err == nil {
		t.Fatal("run with no paths returned a nil error")
	}
}
