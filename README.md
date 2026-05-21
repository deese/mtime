# mtime

`mtime` is a clone of the Unix `time` utility for Windows. It measures the execution time of a command and prints three metrics to `stderr`:

- `real`: wall-clock time (total elapsed time).
- `user`: CPU time spent in user mode.
- `sys`: CPU time spent in kernel mode.

## Usage

```powershell
mtime <command> [args...]
```

## Example

```powershell
mtime cmd /c "echo hello"
```

Output:

```
hello

real    0m0.751s
user    0m0.047s
sys     0m0.453s
```

## Building

Requires [Go](https://go.dev/).

```powershell
go build -o mtime.exe ./src/
```

Cross-compile from Linux/macOS:

```bash
GOOS=windows GOARCH=amd64 go build -o mtime.exe ./src/
```

Supported architectures: `amd64`, `arm64`, `386`.

## How it works

`mtime` spawns the target command as a child process, redirecting `stdin`, `stdout`, and `stderr` transparently. It uses the Windows API (`GetProcessTimes`) to retrieve CPU times for the child process and prints the results when the command finishes. The exit code of the child is propagated back to the caller.
