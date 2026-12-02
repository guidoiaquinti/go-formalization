package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestVerificationLock(t *testing.T) {
	t.Chdir(t.TempDir())
	err := withVerificationLock(func() error {
		return withVerificationLock(func() error {
			t.Fatal("a second verification acquired the lock")
			return nil
		})
	})
	if err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("want lock contention, got %v", err)
	}
	if err := withVerificationLock(func() error { return nil }); err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
}

func TestVerificationCancellationStopsDescendants(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// The child inherits stdout. Killing only the shell would leave the pipe
	// open until WaitDelay expires.
	cmd := verificationCommand(ctx, "sh", "-c", "sleep 30 & echo ready; wait")
	ready := make(chan struct{})
	cmd.Stdout = &readyWriter{ready: ready}
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("command exited before starting the child: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("command did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled command succeeded")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("descendant kept stdout open after cancellation")
	}
}

type readyWriter struct {
	ready chan struct{}
}

func (w *readyWriter) Write(data []byte) (int, error) {
	if bytes.Contains(data, []byte("ready")) {
		close(w.ready)
	}
	return len(data), nil
}
