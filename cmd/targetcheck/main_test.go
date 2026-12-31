package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBatch(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.srt")
	if err := os.WriteFile(file, []byte("1\n00:00:04,500 --> 00:00:04,750\nThe ferry is leaving.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, log bytes.Buffer
	if status := run([]string{"-fail", file}, &out, &log); status != 1 || !strings.Contains(out.String(), "speed") {
		t.Fatal(status, log.String(), out.String())
	}
	out.Reset()
	if status := run([]string{"-fail", file + ".missing", file}, &out, &log); status != 2 || strings.Count(out.String(), "\n") != 2 || !strings.Contains(out.String(), "speed") {
		t.Fatal(status, log.String(), out.String())
	}
	out.Reset()
	if status := run([]string{file}, &out, &log); status != 0 {
		t.Fatal(status)
	}
}
