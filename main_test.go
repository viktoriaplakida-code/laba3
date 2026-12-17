package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/viktoriaplakida-code/laba3/analyzer"
)

func TestOfflineCLIAndReport(t *testing.T) {
	dir := t.TempDir()
	data := analyzer.NewDataset("Фентезі", []int{20, 150, 151, 400, 401}, "2026-12-16T21:23:36+02:00", "навчальний генератор books", nil)
	raw, err := analyzer.EncodeDataset(data)
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(input, raw, 0644); err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "report.html")

	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "offline", "--input", input, "--report", report}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if _, err := os.Stat(report); err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "Фентезі") {
		t.Fatal("у звіт не потрапив предметний параметр")
	}
}

func TestForbiddenOfflineFlagsAndExistingOutput(t *testing.T) {
	dir := t.TempDir()
	data := analyzer.NewDataset("Фентезі", []int{20, 150, 151, 400, 401}, "2026-12-16T21:23:36+02:00", "навчальний генератор books", nil)
	raw, _ := analyzer.EncodeDataset(data)
	input := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(input, raw, 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "offline", "--input", input, "--count", "20"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("очікувався code 2, отримано %d", code)
	}

	report := filepath.Join(dir, "existing.html")
	if err := os.WriteFile(report, []byte("старий зміст"), 0644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"analyze", "--mode", "offline", "--input", input, "--report", report}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("очікувався code 1, отримано %d", code)
	}
	got, _ := os.ReadFile(report)
	if string(got) != "старий зміст" {
		t.Fatalf("наявний файл змінено: %s", got)
	}
}
