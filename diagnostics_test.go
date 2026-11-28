package main

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestApplicationLogRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "application.log")
	writer := &applicationLog{path: path}
	for _, data := range [][]byte{bytes.Repeat([]byte("x"), applicationLogLimit+1), []byte("latest\n")} {
		if n, err := writer.Write(data); err != nil || n != len(data) {
			t.Fatalf("write: %d, %v", n, err)
		}
	}
	previous, err := os.ReadFile(path + ".previous")
	if err != nil || len(previous) != applicationLogLimit {
		t.Fatalf("rotation: %d, %v", len(previous), err)
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != "latest\n" {
		t.Fatalf("latest log: %q, %v", current, err)
	}
	if info, err := os.Stat(path); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
		t.Fatalf("log permissions: %v, %v", info, err)
	}
}

func TestApplicationCrashReportSurvivesRestart(t *testing.T) {
	directory := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"panic", "normal", "normal"} {
		command := exec.CommandContext(t.Context(), executable, "-test.run=^TestApplicationDiagnosticsChild$")
		command.Env = append(os.Environ(), "LINN_DIAGNOSTICS_TEST_DIR="+directory, "LINN_DIAGNOSTICS_TEST_MODE="+mode)
		output, err := command.CombinedOutput()
		if (err != nil) != (mode == "panic") {
			t.Fatalf("child %s: %v, %s", mode, err, output)
		}
		path := filepath.Join(directory, "crash.log")
		if mode != "panic" {
			path += ".previous"
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "diagnostic-test-panic") || !strings.Contains(string(data), "TestApplicationDiagnosticsChild") {
			t.Fatalf("missing crash stack after %s: %v", mode, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(directory, "application.log"))
	if err != nil || strings.Count(string(data), "diagnostic-test-start") != 3 {
		t.Fatalf("missing startup records: %v", err)
	}
}

func TestApplicationDiagnosticsChild(t *testing.T) {
	directory := os.Getenv("LINN_DIAGNOSTICS_TEST_DIR")
	if directory == "" {
		return
	}
	if err := configureApplicationDiagnostics(directory); err != nil {
		t.Fatal(err)
	}
	slog.Info("diagnostic-test-start")
	if os.Getenv("LINN_DIAGNOSTICS_TEST_MODE") == "panic" {
		panic("diagnostic-test-panic")
	}
}
