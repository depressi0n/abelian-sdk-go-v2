package abelian

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSDKStartupWithoutFileLogging(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Package initialization runs before tests, so start a fresh process in each directory.
	start := func(t *testing.T, dir string) {
		t.Helper()
		cmd := exec.Command(exe, "-test.run=^$")
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("SDK startup failed: %v\n%s", err, output)
		}
	}

	t.Run("writable directory", func(t *testing.T) {
		dir := t.TempDir()
		start(t, dir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("SDK startup created files: %v", entries)
		}
	})
	t.Run("both log paths blocked", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".abelian"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(dir, "sdk.log"), 0700); err != nil {
			t.Fatal(err)
		}
		start(t, dir)
	})
}
