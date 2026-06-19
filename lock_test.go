package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAcquireValidation(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		timeout time.Duration
		poll    time.Duration
		wantErr string
	}{
		{name: "empty path", path: "", timeout: 0, poll: time.Millisecond, wantErr: "lock path"},
		{name: "zero poll uses default", path: filepath.Join(t.TempDir(), "job.lock"), timeout: 0, poll: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lock, err := Acquire(tt.path, tt.timeout, tt.poll)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Acquire() error = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Acquire() error = %v", err)
			}
			if err := lock.Close(); err != nil {
				t.Fatalf("Close() error = %v", err)
			}
		})
	}
}

func TestAcquireTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	first, err := Acquire(path, 0, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("first Acquire() error = %v", err)
	}
	defer func() {
		if err := first.Close(); err != nil {
			t.Fatalf("first Close() error = %v", err)
		}
	}()

	_, err = Acquire(path, 40*time.Millisecond, 5*time.Millisecond)
	if !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("second Acquire() error = %v, want ErrLockTimeout", err)
	}
}

func TestLockMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	lock, err := Acquire(path, 0, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	if err := lock.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "pid=") || !strings.Contains(text, "acquired=") {
		t.Fatalf("metadata = %q, want pid and acquired fields", text)
	}
}
