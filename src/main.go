package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: mtime <command> [args...]")
		os.Exit(1)
	}

	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "mtime: failed to start command: %v\n", err)
		os.Exit(126)
	}

	// Duplicate a process handle so we can query times after the process exits.
	var procHandle syscall.Handle
	if cmd.Process != nil {
		h, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(cmd.Process.Pid))
		if err == nil {
			procHandle = h
		}
	}

	err := cmd.Wait()
	elapsed := time.Since(start)

	var userTime, sysTime time.Duration
	if procHandle != 0 {
		var creationTime, exitTime, kernelTime, userTimeFT syscall.Filetime
		if errTimes := syscall.GetProcessTimes(procHandle, &creationTime, &exitTime, &kernelTime, &userTimeFT); errTimes == nil {
			userTime = filetimeToDuration(&userTimeFT)
			sysTime = filetimeToDuration(&kernelTime)
		}
		syscall.CloseHandle(procHandle)
	}

	fmt.Fprintln(os.Stderr)
	printDuration("real", elapsed)
	printDuration("user", userTime)
	printDuration("sys ", sysTime)

	if exitErr, ok := err.(*exec.ExitError); ok {
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
			os.Exit(status.ExitStatus())
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "mtime: command failed: %v\n", err)
		os.Exit(1)
	}
}

func filetimeToDuration(ft *syscall.Filetime) time.Duration {
	n := int64(ft.HighDateTime)<<32 + int64(ft.LowDateTime)
	// GetProcessTimes returns elapsed time in 100-nanosecond intervals.
	return time.Duration(n) * 100
}

func printDuration(label string, d time.Duration) {
	minutes := int(d.Minutes())
	seconds := d.Seconds() - float64(minutes)*60
	fmt.Fprintf(os.Stderr, "%s\t%dm%.3fs\n", label, minutes, seconds)
}
