package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func runCLI(args []string) error {
	if len(args) != 0 {
		switch args[0] {
		case "verify", "diff", "diff-build":
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return withVerificationLock(func() error { return run(ctx, args) })
		}
	}
	return run(context.Background(), args)
}

func withVerificationLock(run func() error) error {
	const dir = "lean/.lake"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "verification.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return errors.New("verification is already running in this checkout")
		}
		return fmt.Errorf("lock verification: %w", err)
	}
	return run()
}

func verificationCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		// The driver may have started Go, Lean, or an overlay test of its own.
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

func verifyPreflight(ctx context.Context, target string) (err error) {
	temp, err := os.MkdirTemp("", "golean-preflight-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	cmd := verificationCommand(ctx, "make", "verify-preflight", "TARGET="+target)
	cmd.Env = append(os.Environ(), scratchEnv(temp)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("verification preflight: %w", err)
	}
	return nil
}

func scratchEnv(dir string) []string {
	return []string{"TMPDIR=" + dir, "TMP=" + dir, "TEMP=" + dir, "GOTMPDIR=" + dir}
}
