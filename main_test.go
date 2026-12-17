package main

import (
	"bytes"
	"encoding/json"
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

func TestCompareCLIWritesPositionalDiffAndNullForMissingValue(t *testing.T) {
	dir := t.TempDir()
	left := analyzer.NewDataset("Фентезі", []int{20, 150, 151, 400, 401}, "2026-12-16T21:23:36+02:00", "generator", nil)
	right := analyzer.NewDataset("Фентезі", []int{20, 150, 151, 401, 401, 500}, "2026-12-17T21:23:36+02:00", "other generator", nil)
	leftPath := filepath.Join(dir, "before.json")
	rightPath := filepath.Join(dir, "after.json")
	writeDataset(t, leftPath, left)
	writeDataset(t, rightPath, right)
	outputPath := filepath.Join(dir, "diff.json")

	var stdout, stderr bytes.Buffer
	code := run([]string{"compare", "--left", leftPath, "--right", rightPath, "--diff-output", outputPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}

	raw, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	var got datasetDiff
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Equal || !got.SameSubject {
		t.Fatalf("неочікуваний результат рівності: %+v", got)
	}
	if len(got.Changes) != 2 {
		t.Fatalf("очікувалося 2 зміни, отримано %+v", got.Changes)
	}
	first := got.Changes[0]
	if first.Index != 4 || first.Before == nil || *first.Before != 400 || first.After == nil || *first.After != 401 {
		t.Fatalf("неправильна зміна на позиції 4: %+v", first)
	}
	second := got.Changes[1]
	if second.Index != 6 || second.Before != nil || second.After == nil || *second.After != 500 {
		t.Fatalf("відсутнє значення має бути null на позиції 6: %+v", second)
	}
	if strings.Contains(string(raw), "retrieved_at") {
		t.Fatalf("час отримання не має входити до diff: %s", raw)
	}
}

func TestCompareCLIEqualIgnoresRetrievalTimeAndReportsSubjectMismatch(t *testing.T) {
	tests := []struct {
		name         string
		rightSubject string
		wantEqual    bool
		wantSame     bool
	}{
		{name: "same data", rightSubject: "Фентезі", wantEqual: true, wantSame: true},
		{name: "different subject", rightSubject: "Детектив", wantEqual: false, wantSame: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			left := analyzer.NewDataset("Фентезі", []int{20, 150, 151, 400, 401}, "2026-12-16T21:23:36+02:00", "generator", nil)
			right := analyzer.NewDataset(test.rightSubject, []int{20, 150, 151, 400, 401}, "2026-12-17T21:23:36+02:00", "other generator", nil)
			leftPath := filepath.Join(dir, "before.json")
			rightPath := filepath.Join(dir, "after.json")
			writeDataset(t, leftPath, left)
			writeDataset(t, rightPath, right)
			outputPath := filepath.Join(dir, "diff.json")

			var stdout, stderr bytes.Buffer
			code := run([]string{"compare", "--left", leftPath, "--right", rightPath, "--diff-output", outputPath}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			raw, err := os.ReadFile(outputPath)
			if err != nil {
				t.Fatal(err)
			}
			var got datasetDiff
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if got.Equal != test.wantEqual || got.SameSubject != test.wantSame || len(got.Changes) != 0 {
				t.Fatalf("неочікуваний diff: %+v", got)
			}
		})
	}
}

func writeDataset(t *testing.T, path string, data *analyzer.Dataset) {
	t.Helper()
	raw, err := analyzer.EncodeDataset(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
}
