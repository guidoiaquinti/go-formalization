package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func marker() runtime.StackRecord {
	var result runtime.StackRecord
	for i := range result.Stack0 {
		result.Stack0[i] = 1
	}
	return result
}

func framePresent(record runtime.StackRecord, name string) bool {
	frames := runtime.CallersFrames(record.Stack())
	for {
		frame, more := frames.Next()
		if frame.Function != "" && (name == "" || frame.Function == name) {
			return true
		}
		if !more {
			return false
		}
	}
}

func report(kind string, size, n int, ok bool, written int) {
	fmt.Printf("%s %d %d|%d %t %d\n", kind, n, size, n, ok, written)
}

func verifyThreadProfile() error {
	// Each locked worker retains its own OS thread until the group is released.
	const workers = 2
	ready := make(chan struct{}, workers)
	release := make(chan struct{})
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			ready <- struct{}{}
			<-release
		})
	}
	defer func() {
		close(release)
		group.Wait()
	}()
	for range workers {
		<-ready
	}

	count, ok := runtime.ThreadCreateProfile(nil)
	if count < workers+1 || ok {
		return fmt.Errorf("nil thread profile returned n=%d ok=%t with %d locked workers", count, ok, workers)
	}
	const generous = 128
	if count+1 >= generous {
		return fmt.Errorf("native thread count %d exceeded fixture bound", count)
	}
	sentinel := marker()
	for _, size := range []int{0, 1, count - 1, count, count + 1, generous} {
		storage := make([]runtime.StackRecord, size+2)
		for i := range storage {
			storage[i] = sentinel
		}
		n, ok := runtime.ThreadCreateProfile(storage[:size])
		if n < workers+1 || ok != (size >= n) {
			return fmt.Errorf("thread profile size %d returned n=%d ok=%t", size, n, ok)
		}
		written := 0
		if ok {
			written = n
			var resolvable bool
			for i, record := range storage[:n] {
				if record == sentinel {
					return fmt.Errorf("thread profile left successful record %d untouched", i)
				}
				resolvable = resolvable || framePresent(record, "")
			}
			if !resolvable {
				return fmt.Errorf("no thread creation PC resolved")
			}
		}
		for _, record := range storage[written:] {
			if record != sentinel {
				return fmt.Errorf("thread profile size %d wrote outside successful records", size)
			}
		}
		report("thread", size, n, ok, written)
	}
	return nil
}

//go:noinline
func blockWorker(ready chan<- struct{}, release <-chan struct{}) {
	ready <- struct{}{}
	<-release
}

func collectBlockingEvents() error {
	const workers = 3
	ready := make(chan struct{}, workers)
	release := make(chan struct{})
	var group sync.WaitGroup

	runtime.SetBlockProfileRate(1)
	defer runtime.SetBlockProfileRate(0)
	for range workers {
		group.Go(func() { blockWorker(ready, release) })
	}
	defer func() {
		close(release)
		group.Wait()
	}()
	for range workers {
		<-ready
	}

	// Confirm that the workers reached the receive rather than inferring it
	// from elapsed time or scheduling order.
	buf := make([]byte, 65536)
	for range 128 {
		n := runtime.Stack(buf, true)
		if n == len(buf) {
			return fmt.Errorf("goroutine snapshot did not fit fixture buffer")
		}
		blocked := 0
		for _, trace := range strings.Split(string(buf[:n]), "\n\n") {
			header, _, _ := strings.Cut(trace, "\n")
			if strings.Contains(header, "[chan receive]:") && strings.Contains(trace, "\nmain.blockWorker(") {
				blocked++
			}
		}
		if blocked == workers {
			return nil
		}
		runtime.Gosched()
	}
	return fmt.Errorf("workers did not reach blocked receive")
}

func verifyBlockProfile() error {
	if n, ok := runtime.BlockProfile(nil); n != 0 || !ok {
		return fmt.Errorf("initial block profile returned n=%d ok=%t", n, ok)
	}
	report("block", 0, 0, true, 0)
	if err := collectBlockingEvents(); err != nil {
		return err
	}
	n, ok := runtime.BlockProfile(nil)
	if n < 1 || n > 32 || ok {
		return fmt.Errorf("nil block profile returned n=%d ok=%t", n, ok)
	}
	sentinel := runtime.BlockProfileRecord{Count: -1, Cycles: -1, StackRecord: marker()}
	for size := 0; size <= n+1; size++ {
		storage := make([]runtime.BlockProfileRecord, size+2)
		for i := range storage {
			storage[i] = sentinel
		}
		count, ok := runtime.BlockProfile(storage[:size])
		if count != n || ok != (size >= n) {
			return fmt.Errorf("block profile size %d returned n=%d ok=%t, want count %d", size, count, ok, n)
		}
		written := 0
		if ok {
			written = n
			var events int64
			for _, record := range storage[:n] {
				if record.Count <= 0 || record.Cycles <= 0 || len(record.Stack()) == 0 {
					return fmt.Errorf("invalid captured block record %+v", record)
				}
				if framePresent(record.StackRecord, "main.blockWorker") {
					events += record.Count
				}
			}
			if events != 3 {
				return fmt.Errorf("found %d fixture receive events, want 3", events)
			}
		}
		for _, record := range storage[written:] {
			if record != sentinel {
				return fmt.Errorf("block profile size %d wrote outside successful records", size)
			}
		}
		report("block", size, count, ok, written)
	}
	return nil
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var input strings.Builder
	var wants []string
	for _, kind := range []string{"thread", "block"} {
		child := exec.Command(exe, kind)
		child.Env = append(os.Environ(), "GOMAXPROCS=1", "GODEBUG=updatemaxprocs=0", "GOGC=off")
		raw, err := child.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s profile child: %w\n%s", kind, err, raw)
		}
		for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
			row, want, ok := strings.Cut(line, "|")
			if !ok {
				return fmt.Errorf("malformed %s profile output %q", kind, line)
			}
			fmt.Fprintln(&input, row)
			wants = append(wants, want)
		}
	}
	for i, got := range check.LeanRows("godiff-runtime-profile-buffers", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d thread and block profile snapshots.\n", len(wants))
	return nil
}

func main() {
	var err error
	switch {
	case len(os.Args) <= 1:
		err = run()
	case os.Args[1] == "thread":
		err = verifyThreadProfile()
	case os.Args[1] == "block":
		err = verifyBlockProfile()
	default:
		err = fmt.Errorf("unknown fixture mode")
	}
	if err != nil {
		log.Fatal(err)
	}
}
