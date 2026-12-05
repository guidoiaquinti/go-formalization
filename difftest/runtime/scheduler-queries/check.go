package main

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func visibleCPUs() (int, error) {
	switch runtime.GOOS {
	case "darwin":
		output, err := exec.Command("/usr/bin/getconf", "_NPROCESSORS_ONLN").CombinedOutput()
		if err != nil {
			return 0, fmt.Errorf("getconf _NPROCESSORS_ONLN: %w (%s)", err, output)
		}
		return strconv.Atoi(strings.TrimSpace(string(output)))
	case "linux":
		data, err := os.ReadFile("/proc/thread-self/status")
		if err != nil {
			return 0, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			mask, ok := strings.CutPrefix(line, "Cpus_allowed:")
			if !ok {
				continue
			}
			var count int
			for _, digit := range strings.ReplaceAll(strings.TrimSpace(mask), ",", "") {
				n, err := strconv.ParseUint(string(digit), 16, 4)
				if err != nil {
					return 0, err
				}
				count += bits.OnesCount8(uint8(n))
			}
			return count, nil
		}
		return 0, fmt.Errorf("no CPU allowance mask in /proc/thread-self/status")
	default:
		return 0, fmt.Errorf("no CPU oracle on %s", runtime.GOOS)
	}
}

// parkedCount counts a quiescent worker group in this standalone process.
// Each ready signal precedes a gate that keeps its worker alive during sampling.
func parkedCount(workers int) (active, after int) {
	ready := make(chan struct{}, workers)
	release := make(chan struct{})
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			ready <- struct{}{}
			<-release
		})
	}
	for range workers {
		<-ready
	}
	active = runtime.NumGoroutine()
	close(release)
	group.Wait()

	// WaitGroup completion may become visible just before the worker exits.
	deadline := time.Now().Add(time.Second)
	for {
		after = runtime.NumGoroutine()
		if after == 1 || time.Now().After(deadline) {
			return active, after
		}
		runtime.Gosched()
	}
}

func run() error {
	initial := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(initial)

	var input strings.Builder
	var wants []string
	if runtime.NumGoroutine() != 1 {
		return fmt.Errorf("standalone process must start with one user goroutine")
	}
	runtime.GOMAXPROCS(1)
	for workers := 0; workers <= 8; workers++ {
		active, after := parkedCount(workers)
		if active != workers+1 || after != 1 {
			return fmt.Errorf("%d workers: active=%d after=%d, want %d and 1", workers, active, after, workers+1)
		}
		fmt.Fprintf(&input, "goroutine %d\ngoroutine 1\n", workers+1)
		wants = append(wants, strconv.Itoa(workers+1), "1")
	}

	cpu, err := visibleCPUs()
	if err != nil {
		return err
	}
	if cpu < 1 {
		return fmt.Errorf("OS reported %d visible CPUs", cpu)
	}
	for current := 1; current <= 4; current++ {
		for requested := -2; requested <= 4; requested++ {
			runtime.GOMAXPROCS(current)
			previous := runtime.GOMAXPROCS(requested)
			next := runtime.GOMAXPROCS(0)
			wantNext := current
			if requested > 0 {
				wantNext = requested
			}
			if previous != current || next != wantNext {
				return fmt.Errorf("GOMAXPROCS(%d) from %d: previous=%d next=%d, want %d %d",
					requested, current, previous, next, current, wantNext)
			}
			fmt.Fprintf(&input, "set %d %d\n", current, requested)
			wants = append(wants, fmt.Sprintf("%d %d", current, wantNext))
		}
		runtime.GOMAXPROCS(current)
		if got := runtime.NumCPU(); got != cpu {
			return fmt.Errorf("NumCPU with GOMAXPROCS %d: got %d, OS reports %d", current, got, cpu)
		}
		fmt.Fprintf(&input, "cpu %d\n", cpu)
		wants = append(wants, strconv.Itoa(cpu))
	}

	runtime.GOMAXPROCS(initial)
	if restored := runtime.GOMAXPROCS(0); restored != initial {
		return fmt.Errorf("restored GOMAXPROCS %d, want %d", restored, initial)
	}
	for i, row := range check.LeanRows("godiff-runtime-scheduler-queries", len(wants), strings.NewReader(input.String())) {
		if row != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, row, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic scheduler query rows.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
