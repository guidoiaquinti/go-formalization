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
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Lo, Hi, Ts, Delta              int64
	Failed, Source, Target, Thread int
	G, PrevG                       [5]int64
	T, PrevT                       [3]int64
	Want                           string
}

func counters(values []int64) string {
	fields := make([]string, len(values))
	for i, v := range values {
		fields[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(fields, ",")
}

func spec(tc testCase) string {
	gCode, tCode := 0, 0
	if tc.Source < 0 || tc.Source >= len(tc.G) {
		gCode = 2
	} else {
		tc.G[tc.Source]--
		if tc.Target < 0 || tc.Target >= len(tc.G) {
			gCode = 2
		} else {
			tc.G[tc.Target]++
		}
	}
	if tc.Thread < 0 || tc.Thread >= len(tc.T) {
		tCode = 2
	} else {
		tc.T[tc.Thread] += tc.Delta
	}
	gEvent, tEvent := "-", "-"
	if gCode == 0 && tc.G != tc.PrevG {
		if tc.Lo <= tc.Ts && tc.Ts <= tc.Hi {
			gEvent = fmt.Sprintf("%d:%d,%d,%d", math.Float64bits(float64(tc.Ts)/1000), uint64(tc.G[2]), uint64(tc.G[1]), uint64(tc.G[4]))
			gCode = tc.Failed
		}
		if gCode == 0 {
			tc.PrevG = tc.G
		}
	}
	if tCode == 0 && tc.T != tc.PrevT {
		if tc.Lo <= tc.Ts && tc.Ts <= tc.Hi {
			tEvent = fmt.Sprintf("%d:%d,%d", math.Float64bits(float64(tc.Ts)/1000), tc.T[2], tc.T[0])
			tCode = tc.Failed
		}
		if tCode == 0 {
			tc.PrevT = tc.T
		}
	}
	return fmt.Sprintf("%d:%s:%s:%s|%d:%s:%s:%s", gCode, counters(tc.G[:]), counters(tc.PrevG[:]), gEvent,
		tCode, counters(tc.T[:]), counters(tc.PrevT[:]), tEvent)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d", tc.Lo, tc.Hi, tc.Ts, tc.Failed, tc.Source, tc.Target, tc.Thread, tc.Delta)
		for _, part := range [][]int64{tc.G[:], tc.PrevG[:], tc.T[:], tc.PrevT[:]} {
			for _, value := range part {
				fmt.Fprintf(&input, " %d", value)
			}
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for from := -1; from <= 5; from++ {
		for to := -1; to <= 5; to++ {
			for fail := range 2 {
				add(testCase{Lo: -1, Hi: 1, Ts: 1, Source: from, Target: to, Thread: to % 4, Failed: fail, Delta: 1,
					G: [5]int64{math.MinInt64, 0, math.MaxInt64, -1, 0}, T: [3]int64{math.MaxInt64, 0, 1}})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			tc := testCase{Lo: -1000, Hi: 1000, Ts: int64(random.Uint64()), Failed: random.IntN(2), Source: random.IntN(7) - 1,
				Target: random.IntN(7) - 1, Thread: random.IntN(5) - 1, Delta: int64(random.Uint64())}
			for j := range tc.G {
				tc.G[j] = int64(random.Uint64())
				tc.PrevG[j] = int64(random.Uint64())
			}
			for j := range tc.T {
				tc.T[j] = int64(random.Uint64())
				tc.PrevT[j] = int64(random.Uint64())
			}
			if i%2 == 0 {
				tc.Ts = tc.Hi
			}
			if i%3 == 0 {
				tc.PrevG, tc.PrevT = tc.G, tc.T
			}
			if i%4 == 0 {
				tc.Target, tc.Delta = tc.Source, 0
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-scheduler-counters", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-scheduler-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_SCHEDULER_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/scheduler-counters/testdata/scheduler_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanSchedulerCounters", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched both scheduler updates on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
