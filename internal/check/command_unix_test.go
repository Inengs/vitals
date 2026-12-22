//go:build !windows

package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestCommandCheckKillsProcessGroup(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	cmd := &commandCheck{run: "sleep 30 & echo $! > " + pidFile + "; wait"}

	ctx, cancel := context.WithTimeout(execCtx(), 300*time.Millisecond)
	defer cancel()
	got := cmd.Run(ctx)
	if got.Status != Fail {
		t.Fatalf("Status = %v, want Fail: %+v", got.Status, got)
	}

	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("grandchild pid file: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("parse grandchild pid %q: %v", data, err)
	}

	// The backgrounded sleep must be dead, not just the shell.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Fatalf("grandchild process %d still alive after timeout kill", pid)
}
