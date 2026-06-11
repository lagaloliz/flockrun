package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const usageText = `usage: flockrun [flags] LOCK_PATH -- COMMAND [ARGS...]

Acquire an advisory lock on LOCK_PATH, then run COMMAND under it.
`

type options struct {
	lockPath string
	command  []string
	timeout  time.Duration
	poll     time.Duration
	quiet    bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageText)
			return 0
		}
		fmt.Fprintf(stderr, "flockrun: %v\n\n%s", err, usageText)
		return 2
	}

	lock, err := Acquire(opts.lockPath, opts.timeout, opts.poll)
	if err != nil {
		if errors.Is(err, ErrLockTimeout) {
			fmt.Fprintf(stderr, "flockrun: %v\n", err)
			return 124
		}
		fmt.Fprintf(stderr, "flockrun: %v\n", err)
		return 2
	}
	defer func() {
		if err := lock.Close(); err != nil {
			fmt.Fprintf(stderr, "flockrun: %v\n", err)
		}
	}()

	if !opts.quiet {
		fmt.Fprintf(stderr, "flockrun: acquired %s\n", opts.lockPath)
	}
	return runCommand(opts.command, stdout, stderr)
}

func parseArgs(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.DurationVar(&opts.timeout, "timeout", 0, "maximum wait for the lock")
	fs.DurationVar(&opts.poll, "poll", 50*time.Millisecond, "lock retry interval")
	fs.BoolVar(&opts.quiet, "quiet", false, "suppress the acquisition message")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	rest := fs.Args()
	if len(rest) < 3 {
		return opts, errors.New("LOCK_PATH, --, and COMMAND are required")
	}
	if rest[1] != "--" {
		return opts, errors.New("separator -- must appear before COMMAND")
	}
	opts.lockPath = rest[0]
	opts.command = rest[2:]
	if opts.lockPath == "" {
		return opts, errors.New("lock path must not be empty")
	}
	if opts.poll <= 0 {
		return opts, errors.New("poll interval must be positive")
	}
	if opts.timeout < 0 {
		return opts, errors.New("timeout must not be negative")
	}
	return opts, nil
}

func runCommand(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 {
		fmt.Fprintln(stderr, "flockrun: command is required")
		return 2
	}

	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "flockrun: start command: %v\n", err)
		return 127
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case sig := <-signals:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
		case <-done:
		}
	}()

	err := cmd.Wait()
	close(done)
	signal.Stop(signals)

	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code := exitErr.ExitCode(); code >= 0 {
			return code
		}
		return 1
	}
	fmt.Fprintf(stderr, "flockrun: wait command: %v\n", err)
	return 1
}
