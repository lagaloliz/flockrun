package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

var (
	ErrLockBusy    = errors.New("lock is held by another process")
	ErrLockTimeout = errors.New("timed out waiting for lock")
)

type FileLock struct {
	file *os.File
}

func Acquire(path string, timeout, poll time.Duration) (*FileLock, error) {
	if path == "" {
		return nil, errors.New("lock path must not be empty")
	}
	if poll <= 0 {
		poll = 50 * time.Millisecond
	}
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}

	for {
		lock, err := tryAcquire(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, ErrLockBusy) {
			return nil, err
		}
		if timeout > 0 && time.Now().After(deadline) {
			return nil, ErrLockTimeout
		}
		time.Sleep(poll)
	}
}

func tryAcquire(path string) (*FileLock, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		releaseFile(f)
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrLockBusy
		}
		return nil, fmt.Errorf("flock: %w", err)
	}
	if err := writeMetadata(f); err != nil {
		releaseFile(f)
		return nil, err
	}
	return &FileLock{file: f}, nil
}

func writeMetadata(f *os.File) error {
	if err := f.Truncate(0); err != nil {
		return fmt.Errorf("truncate lock file: %w", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return fmt.Errorf("seek lock file: %w", err)
	}
	meta := fmt.Sprintf("pid=%d acquired=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	if _, err := f.WriteString(meta); err != nil {
		return fmt.Errorf("write lock metadata: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync lock metadata: %w", err)
	}
	return nil
}

func releaseFile(f *os.File) {
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
}

func (l *FileLock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	unlockErr := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if unlockErr != nil {
		return fmt.Errorf("unlock: %w", unlockErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close lock: %w", closeErr)
	}
	return nil
}
