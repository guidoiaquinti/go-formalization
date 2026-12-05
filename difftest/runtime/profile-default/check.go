package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const stableDebug = "GODEBUG=containermaxprocs=0,updatemaxprocs=0"

func defaultChild() {
	initial := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(initial)
	for _, custom := range []int{1, 4, runtime.NumCPU()} {
		runtime.GOMAXPROCS(custom)
		runtime.SetDefaultGOMAXPROCS()
		fmt.Printf("%d %d %d\n", initial, custom, runtime.GOMAXPROCS(0))
	}
}

func checkDefaults(input *strings.Builder, wants *[]string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	native := runtime.NumCPU()
	for _, startup := range []int{0, 1, 3} {
		cmd := exec.Command(exe, "observe-default")
		cmd.Env = []string{stableDebug}
		for _, value := range os.Environ() {
			if !strings.HasPrefix(value, "GODEBUG=") && !strings.HasPrefix(value, "GOMAXPROCS=") {
				cmd.Env = append(cmd.Env, value)
			}
		}
		initial := native
		if startup != 0 {
			cmd.Env = append(cmd.Env, fmt.Sprintf("GOMAXPROCS=%d", startup))
			initial = startup
		}
		raw, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("observe defaults: %w\n%s", err, raw)
		}
		var expected strings.Builder
		for _, custom := range []int{1, 4, native} {
			fmt.Fprintf(&expected, "%d %d %d\n", initial, custom, native)
			fmt.Fprintf(input, "set %d %d %d\n", custom, startup, native)
			*wants = append(*wants, strconv.Itoa(native))
		}
		if string(raw) != expected.String() {
			return fmt.Errorf("startup GOMAXPROCS=%d: Go = %q, want %q", startup, raw, expected.String())
		}
	}
	return nil
}

//go:noinline
func profileWorker(ready chan<- struct{}, release <-chan struct{}) {
	ready <- struct{}{}
	<-release
}

func profileIdentity(rec runtime.StackRecord) (worker, current bool, err error) {
	pcs := rec.Stack()
	if len(pcs) == 0 {
		return false, false, fmt.Errorf("empty captured stack")
	}
	for _, pc := range rec.Stack0[len(pcs):] {
		if pc != 0 {
			return false, false, fmt.Errorf("nonzero stack padding")
		}
	}
	frames := runtime.CallersFrames(pcs)
	for {
		frame, more := frames.Next()
		switch frame.Function {
		case "main.profileWorker":
			worker = true
		case "main.checkProfiles":
			current = true
		}
		if !more {
			return worker, current, nil
		}
	}
}

func checkProfiles(workers int, input *strings.Builder, wants *[]string) error {
	ready := make(chan struct{}, workers)
	release := make(chan struct{})
	var group sync.WaitGroup
	for range workers {
		group.Go(func() { profileWorker(ready, release) })
	}
	defer func() {
		close(release)
		group.Wait()
	}()
	for range workers {
		<-ready
	}

	count := workers + 1
	n, ok := runtime.GoroutineProfile(nil)
	if n != count || ok {
		return fmt.Errorf("nil profile with %d workers returned %d, %t", workers, n, ok)
	}
	withSize := func(size int) error {
		var sentinel runtime.StackRecord
		for i := range sentinel.Stack0 {
			sentinel.Stack0[i] = 1
		}
		storage := make([]runtime.StackRecord, count+3)
		for i := range storage {
			storage[i] = sentinel
		}
		n, ok := runtime.GoroutineProfile(storage[:size])
		if n != count || ok != (size >= count) {
			return fmt.Errorf("profile %d workers capacity %d returned %d, %t", workers, size, n, ok)
		}
		copied := 0
		if ok {
			copied = n
			var workerSeen, selfSeen int
			for _, entry := range storage[:n] {
				worker, self, err := profileIdentity(entry)
				if err != nil {
					return err
				}
				if worker {
					workerSeen++
				}
				if self {
					selfSeen++
				}
			}
			if workerSeen != workers || selfSeen != 1 {
				return fmt.Errorf("profile resolved %d worker stacks and %d current stacks, want %d and 1",
					workerSeen, selfSeen, workers)
			}
		}
		for _, entry := range storage[copied:] {
			if entry != sentinel {
				return fmt.Errorf("profile capacity %d modified an unwritten record", size)
			}
		}
		fmt.Fprintf(input, "profile %d %d\n", count, size)
		*wants = append(*wants, fmt.Sprintf("%d %t %d", count, ok, copied))
		return nil
	}
	for size := 0; size <= count+2; size++ {
		if err := withSize(size); err != nil {
			return err
		}
	}
	return nil
}

func run() error {
	var input strings.Builder
	var wants []string
	initial := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(initial)
	for workers := 0; workers <= 4; workers++ {
		// WaitGroup completion can precede the worker's final runtime exit.
		// Keep the next profile stationary without timing sleeps.
		for tries := 0; runtime.NumGoroutine() != 1; tries++ {
			if tries == 256 {
				return fmt.Errorf("profile workers did not retire before the next snapshot")
			}
			runtime.Gosched()
		}
		if err := checkProfiles(workers, &input, &wants); err != nil {
			return err
		}
	}
	runtime.GOMAXPROCS(initial)
	if err := checkDefaults(&input, &wants); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-profile-default", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic default-setting and profile rows.\n", len(wants))
	return nil
}

func main() {
	if len(os.Args) > 1 {
		defaultChild()
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
