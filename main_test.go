package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantPath    string
		wantCommand []string
		wantTimeout time.Duration
		wantErr     string
	}{
		{
			name:        "basic command",
			args:        []string{"/tmp/job.lock", "--", "echo", "ok"},
			wantPath:    "/tmp/job.lock",
			wantCommand: []string{"echo", "ok"},
		},
		{
			name:        "flags before lock path",
			args:        []string{"--timeout", "2s", "--quiet", "/tmp/job.lock", "--", "true"},
			wantPath:    "/tmp/job.lock",
			wantCommand: []string{"true"},
			wantTimeout: 2 * time.Second,
		},
		{
			name:    "missing command",
			args:    []string{"/tmp/job.lock", "--"},
			wantErr: "required",
		},
		{
			name:    "missing separator",
			args:    []string{"/tmp/job.lock", "echo", "ok"},
			wantErr: "separator",
		},
		{
			name:    "zero poll",
			args:    []string{"--poll", "0s", "/tmp/job.lock", "--", "true"},
			wantErr: "poll interval",
		},
		{
			name:    "negative timeout",
			args:    []string{"--timeout", "-1s", "/tmp/job.lock", "--", "true"},
			wantErr: "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := parseArgs(tt.args)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseArgs() error = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs() error = %v", err)
			}
			if opts.lockPath != tt.wantPath {
				t.Fatalf("lockPath = %q, want %q", opts.lockPath, tt.wantPath)
			}
			if !reflect.DeepEqual(opts.command, tt.wantCommand) {
				t.Fatalf("command = %#v, want %#v", opts.command, tt.wantCommand)
			}
			if opts.timeout != tt.wantTimeout {
				t.Fatalf("timeout = %v, want %v", opts.timeout, tt.wantTimeout)
			}
		})
	}
}

func TestRunUsageExitCode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run() code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: flockrun") {
		t.Fatalf("stderr = %q, want usage text", stderr.String())
	}
}
