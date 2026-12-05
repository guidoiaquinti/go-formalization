package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func lock(m *sync.Mutex) (raised any) {
	defer func() { raised = recover() }()
	m.Lock()
	return nil
}

func checkAcquisition(m *sync.Mutex) {
	if raised := lock(m); raised != nil {
		log.Fatalf("Lock on a free mutex raised %v", raised)
	}
	if m.TryLock() {
		log.Fatal("TryLock succeeded after Lock acquired the mutex")
	}
	m.Unlock()
	if !m.TryLock() {
		log.Fatal("TryLock failed after release")
	}
	m.Unlock()
}

func unlockNil() (raised any) {
	defer func() { raised = recover() }()
	var m *sync.Mutex
	m.Unlock()
	return nil
}

func checkUnlockedFatal() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "unlock-free")
	output, err := cmd.CombinedOutput()
	var failure *exec.ExitError
	if !errors.As(err, &failure) || !bytes.Contains(output, []byte("fatal error: sync: unlock of unlocked mutex")) {
		log.Fatalf("Unlock on a free mutex: got %v, output %s", err, output)
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "unlock-free" {
		var m sync.Mutex
		m.Unlock()
		return
	}
	checkUnlockedFatal()
	if _, ok := unlockNil().(runtime.Error); !ok {
		log.Fatal("Unlock on a nil receiver did not raise a runtime error")
	}
	if _, ok := lock(nil).(runtime.Error); !ok {
		log.Fatal("Lock on a nil receiver did not raise a runtime error")
	}
	var fresh, reused sync.Mutex
	if !reused.TryLock() {
		log.Fatal("failed to set up reused mutex")
	}
	reused.Unlock()
	checkAcquisition(&fresh)
	checkAcquisition(&reused)

	want := []string{"panic panic", "acquired released", "acquired fatal"}
	for i, got := range check.LeanRows("godiff-sync-mutex-lock", len(want), strings.NewReader("0\n1\n2\n")) {
		if got != want[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Println("3 Go and Lean profiles matched per mutex method")
}
