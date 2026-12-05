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
	"slices"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type traceRange struct {
	Start, Stop int
	EndTime     int64
}

type testCase struct {
	Time, Duration int64
	Util           uint64
	Ranges         []traceRange
	Want           string
}

func spec(tc testCase) string {
	var r traceRange
	if len(tc.Ranges) > 0 {
		i := slices.IndexFunc(tc.Ranges, func(candidate traceRange) bool { return candidate.EndTime > tc.Time })
		if i < 0 {
			i = len(tc.Ranges) - 1
		}
		r = tc.Ranges[i]
	}
	start := strconv.FormatFloat(float64(tc.Time)/1e6, 'g', -1, 64)
	stop := strconv.FormatFloat(float64(tc.Time+tc.Duration)/1e6, 'g', -1, 64)
	return fmt.Sprintf("%d|%d|/trace?view=proc&start=%d&end=%d#%s:%s", tc.Time, tc.Util, r.Start, r.Stop, start, stop)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d", tc.Time, tc.Util, tc.Duration)
		for _, r := range tc.Ranges {
			fmt.Fprintf(&input, " %d %d %d", r.Start, r.Stop, r.EndTime)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for _, now := range []int64{math.MinInt64, -1000001, -1, 0, 1, 1000000, math.MaxInt64} {
		for _, duration := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			add(testCase{Time: now, Duration: duration})
			add(testCase{Time: now, Duration: duration, Util: math.Float64bits(-0.5),
				Ranges: []traceRange{{-5, 0, -1}, {0, 1, 0}, {1, 4, 1}, {4, 10, math.MaxInt64}}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			tc := testCase{Time: int64(random.Uint64()), Duration: int64(random.Uint64()), Util: random.Uint64(),
				Ranges: make([]traceRange, random.IntN(7))}
			for j := range tc.Ranges {
				tc.Ranges[j] = traceRange{int(random.Uint64()), int(random.Uint64()), int64(random.Uint64())}
			}
			if i%2 == 0 && len(tc.Ranges) > 0 {
				tc.Time = tc.Ranges[0].EndTime
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-linked-window", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-linked-window-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_LINKED_WINDOW_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/linked-window/testdata/linked_window_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanLinkedWindow", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched linked MMU windows on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
