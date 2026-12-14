package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunAnalyzeValidation(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantCode  int
		wantError string
	}{
		{name: "missing count", args: []string{"analyze", "--subject", "Вінниця"}, wantCode: 2, wantError: "--count"},
		{name: "count too small", args: []string{"analyze", "--count", "4", "--subject", "Вінниця"}, wantCode: 2, wantError: "--count"},
		{name: "count too large", args: []string{"analyze", "--count", "101", "--subject", "Вінниця"}, wantCode: 2, wantError: "--count"},
		{name: "empty subject", args: []string{"analyze", "--count", "5", "--subject", "   "}, wantCode: 2, wantError: "--subject"},
		{name: "unknown flag", args: []string{"analyze", "--count", "5", "--subject", "Вінниця", "--bad"}, wantCode: 2, wantError: "flag provided"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("code=%d, очікувано=%d", code, tt.wantCode)
			}
			if !strings.Contains(stderr.String(), tt.wantError) {
				t.Errorf("stderr=%q, очікувано текст %q", stderr.String(), tt.wantError)
			}
		})
	}
}
