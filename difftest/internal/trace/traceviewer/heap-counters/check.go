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
	Lo, Hi, Ts                                  int64
	Failed                                      int
	Allocated, Goal, PrevAlloc, PrevGoal, Value uint64
	Want                                        string
}

func spec(tc testCase, op int) string {
	switch op {
	case 1:
		tc.Allocated = tc.Value
	case 2:
		tc.Goal = tc.Value
		if tc.Goal > 1<<50 {
			tc.Goal = 0
		}
	}
	event, panicked := "-", false
	if tc.Allocated != tc.PrevAlloc || tc.Goal != tc.PrevGoal {
		if tc.Lo <= tc.Ts && tc.Ts <= tc.Hi {
			remaining := tc.Goal - min(tc.Goal, tc.Allocated)
			event = fmt.Sprintf("%d:%d:%d", math.Float64bits(float64(tc.Ts)/1000), tc.Allocated, remaining)
			panicked = tc.Failed != 0
		}
		if !panicked {
			tc.PrevAlloc, tc.PrevGoal = tc.Allocated, tc.Goal
		}
	}
	return fmt.Sprintf("%d:%d:%d:%d:%t:%s", tc.Allocated, tc.Goal, tc.PrevAlloc, tc.PrevGoal, panicked, event)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", tc.Lo, tc.Hi, tc.Ts, tc.Failed,
			tc.Allocated, tc.Goal, tc.PrevAlloc, tc.PrevGoal, tc.Value)
		tc.Want = spec(tc, 0) + "|" + spec(tc, 1) + "|" + spec(tc, 2)
		cases = append(cases, tc)
	}
	for failed := range 2 {
		for _, ts := range []int64{-2, -1, 0, 1, 2} {
			for _, value := range []uint64{0, 1, 1<<50 - 1, 1 << 50, 1<<50 + 1, math.MaxUint64} {
				add(testCase{Lo: -1, Hi: 1, Ts: ts, Failed: failed, Value: value})
				add(testCase{Lo: -1, Hi: 1, Ts: ts, Failed: failed, Allocated: value,
					Goal: 1 << 50, PrevAlloc: value, PrevGoal: 1 << 50, Value: value})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			a, b := int64(random.Uint64()), int64(random.Uint64())
			tc := testCase{
				Lo: min(a, b), Hi: max(a, b), Ts: int64(random.Uint64()), Failed: random.IntN(2),
				Allocated: random.Uint64(), Goal: random.Uint64(), PrevAlloc: random.Uint64(),
				PrevGoal: random.Uint64(), Value: random.Uint64(),
			}
			if i%2 == 0 {
				tc.Ts = tc.Lo
			}
			if i%3 == 0 {
				tc.PrevAlloc, tc.PrevGoal = tc.Allocated, tc.Goal
			}
			if i%4 == 0 {
				tc.Value >>= 16
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-heap-counters", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-heap-counters-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_HEAP_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/heap-counters/testdata/heap_counters_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanHeapCounters", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched all three heap operations on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
