package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Stored, Candidate                          uint64
	Start, Stop, Stamp                         int64
	Runnable, Running, Syscall, RuntimeSyscall int64
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(c testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", c.Stored, c.Candidate,
			c.Start, c.Stop, c.Stamp, c.Runnable, c.Running, c.Syscall, c.RuntimeSyscall)
		cases = append(cases, c)
	}
	for mask := range 16 {
		counter := func(bit int) int64 {
			if mask&(1<<bit) != 0 {
				return math.MinInt64 + int64(bit)
			}
			return math.MaxInt64 - int64(bit)
		}
		for _, stamp := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			for _, limits := range [][2]int64{{-1, 1}, {0, 0}, {1, -1}, {math.MinInt64, math.MaxInt64}} {
				add(testCase{math.MaxUint64, 0, limits[0], limits[1], stamp, counter(0), counter(1), counter(2), counter(3)})
				add(testCase{0, math.MaxUint64, limits[0], limits[1], stamp, counter(0), counter(1), counter(2), counter(3)})
			}
		}
	}
	add(testCase{})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			c := testCase{
				Stored: random.Uint64(), Candidate: random.Uint64(), Start: int64(random.Uint64()),
				Stop: int64(random.Uint64()), Stamp: int64(random.Uint64()), Runnable: int64(random.Uint64()),
				Running: int64(random.Uint64()), Syscall: int64(random.Uint64()), RuntimeSyscall: int64(random.Uint64()),
			}
			switch random.IntN(4) {
			case 0:
				c.Candidate = c.Stored
			case 1:
				c.Stamp = c.Start
			case 2:
				c.Stamp = c.Stop
			}
			add(c)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-emitter-state", len(cases), &input) {
		c := cases[i]
		err := "-"
		if min(c.Runnable, c.Running, c.Syscall, c.RuntimeSyscall) < 0 {
			err = fmt.Sprintf("runnable=%d running=%d insyscall=%d insyscallRuntime=%d", c.Runnable, c.Running, c.Syscall, c.RuntimeSyscall)
		}
		within := c.Start <= c.Stamp && c.Stamp <= c.Stop
		if want := fmt.Sprintf("%d|%t|%s", max(c.Stored, c.Candidate), within, err); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, c, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-emitter-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACEVIEWER_STATE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/emitter-state/testdata/emitter_state_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanEmitterState", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched all three emitter operations on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
