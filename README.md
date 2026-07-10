# flockrun

Advisory lock runner for serializing jobs that must not overlap. It takes an exclusive `flock` on a lock file, then executes the command after `--`. A second invocation waits or exits with code 124 when `--timeout` expires.

## Quick start

Install and run a SQLite backup under a shared lock path:

```sh
go install github.com/lagaloliz/flockrun@latest
flockrun --timeout 30s /var/lock/sqlite-backup.lock -- \
  sqlite3 /srv/app.db ".backup '/backups/app.db'"
```

The lock file is created with mode 0600 when missing. The runner prints one acquisition line to stderr unless `--quiet` is set:

```text
flockrun: acquired /var/lock/sqlite-backup.lock
```

## How it works

`Acquire` opens the lock path with `O_CREATE|O_RDWR` and calls `flock(LOCK_EX|LOCK_NB)`. Busy locks are retried at the poll interval until the timeout elapses. After acquisition the file is truncated and written with the holder PID and an RFC3339 timestamp. The lock is released when the child process exits, including non-zero exits.

The command inherits stdin, stdout, and stderr. `SIGINT` and `SIGTERM` received by the runner are forwarded to the child; the lock remains held until the child terminates. This is advisory locking, so unrelated programs that ignore the lock file can still touch the protected resource.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--timeout` | `0` | Maximum wait for the lock; `0` waits indefinitely |
| `--poll` | `50ms` | Retry interval while the lock is busy |
| `--quiet` | `false` | Suppress the acquisition message on stderr |

Arguments before `--` are parsed as flags. The first positional argument is the lock path; everything after `--` is the command and its arguments.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Command completed successfully |
| `1` | Command failed without a usable exit code |
| `2` | Usage, lock-open, or lock-acquisition error |
| `124` | `--timeout` expired before the lock was acquired |
| other | Exit code returned by the child command |

## Project layout

- `main.go` parses flags, acquires the lock, and runs the child.
- `lock.go` contains the advisory lock primitive and metadata write.
- `*_test.go` covers table-driven parsing and lock contention cases.

## Development and tests

```sh
go test ./...
go vet ./...
```

Tests create temporary lock files and verify busy-lock timeouts, metadata, and argument validation. They do not require network access or external services.

## Limitations and license

The implementation targets Unix-like systems where `syscall.Flock` is available. Lock files should live on a local filesystem that honors `flock`. Distributed filesystems may provide weaker guarantees. MIT licensed; see `LICENSE`.
