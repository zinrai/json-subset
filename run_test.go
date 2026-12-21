package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		sub  string
		sup  string
		want int
	}{
		{"contained exits 0", `{"a":1}`, `{"a":1,"b":2}`, exitSuccess},
		{"not contained exits 1", `{"a":1}`, `{"a":2}`, exitFailure},
		{"invalid JSON exits 2", `{"a":`, `{"a":1}`, exitError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCodeFor(t, tt.sub, tt.sup); got != tt.want {
				t.Errorf("exit code = %d, want %d", got, tt.want)
			}
		})
	}
}

func exitCodeFor(t *testing.T, sub, sup string) int {
	t.Helper()
	dir := t.TempDir()
	subFile := filepath.Join(dir, "sub.json")
	supFile := filepath.Join(dir, "sup.json")
	for path, content := range map[string]string{subFile: sub, supFile: sup} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return run([]string{subFile, supFile}, io.Discard, io.Discard)
}
