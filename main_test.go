package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunMetric(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if err := run([]string{"--kg", "70", "--cm", "175"}, &stdout, &stderr); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if got, want := stdout.String(), "BMI 22.9 (normal)\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunImperial(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if err := run([]string{"--lb", "154", "--in", "69"}, &stdout, &stderr); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if got, want := stdout.String(), "BMI 22.7 (normal)\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestRunValidation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "mixed weights", args: []string{"--kg", "70", "--lb", "154", "--cm", "175"}, wantErr: "use either --kg or --lb, not both"},
		{name: "mixed heights", args: []string{"--kg", "70", "--cm", "175", "--in", "69"}, wantErr: "use either --cm or --in, not both"},
		{name: "missing weight", args: []string{"--cm", "175"}, wantErr: "missing weight: provide --kg or --lb"},
		{name: "missing height", args: []string{"--kg", "70"}, wantErr: "missing height: provide --cm or --in"},
		{name: "zero height", args: []string{"--kg", "70", "--cm", "0"}, wantErr: "missing height: provide --cm or --in"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			err := run(tt.args, &stdout, &stderr)
			if err == nil {
				t.Fatal("run() error = nil, want non-nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("run() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}
