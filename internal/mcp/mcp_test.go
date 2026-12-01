package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritePNG(t *testing.T) {
	data := []byte("png-bytes")

	t.Run("existing directory gets derived file name", func(t *testing.T) {
		dir := t.TempDir()
		got, err := writePNG(data, dir, "fa6", "FaBeer", 64)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(dir, "fa6_FaBeer_64.png")
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		assertFile(t, got, data)
	})

	t.Run("path with separator suffix is a directory", func(t *testing.T) {
		dir := t.TempDir() + string(filepath.Separator)
		got, err := writePNG(data, dir, "go", "GoZap", 256)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(got, dir) {
			t.Fatalf("got %q, want under %q", got, dir)
		}
		assertFile(t, got, data)
	})

	t.Run("missing extension gets .png appended", func(t *testing.T) {
		got, err := writePNG(data, filepath.Join(t.TempDir(), "beer"), "fa6", "FaBeer", 64)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(got, ".png") {
			t.Fatalf("got %q, want .png suffix", got)
		}
		assertFile(t, got, data)
	})

	t.Run("missing parent directory is created", func(t *testing.T) {
		got, err := writePNG(data, filepath.Join(t.TempDir(), "a", "b", "beer.png"), "fa6", "FaBeer", 64)
		if err != nil {
			t.Fatal(err)
		}
		assertFile(t, got, data)
	})

	t.Run("unsafe name characters are sanitized", func(t *testing.T) {
		dir := t.TempDir()
		got, err := writePNG(data, dir, "sl", "Sl:/?", 64)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(got, "sl_Sl____64.png") {
			t.Fatalf("got %q, want sanitized file name", got)
		}
		assertFile(t, got, data)
	})
}

func assertFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("file content = %q, want %q", got, want)
	}
}
