package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type frame struct {
	Name   string `json:"name"`
	Parent int    `json:"parent,omitempty"`
}

type event struct {
	Name  string `json:"name,omitempty"`
	Phase string `json:"ph"`
	Time  int    `json:"ts"`
	PID   uint64 `json:"pid"`
	TID   uint64 `json:"tid"`
	Stack int    `json:"sf,omitempty"`
	End   int    `json:"esf,omitempty"`
}

type traceData struct {
	Events []*event         `json:"traceEvents"`
	Frames map[string]frame `json:"stackFrames"`
	Unit   string           `json:"displayTimeUnit"`
}

type testCase struct {
	Limit, Required int
	Frames          [2]string
	Events          []event
	Want            string
}

func encodedLength(v any) int {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return len(data) + 1
}

func references(stack int) []int {
	switch stack {
	case 1:
		return []int{1}
	case 2:
		return []int{2, 1}
	default:
		return nil
	}
}

func spec(tc testCase, sizes []int, frames [2]int, required int) string {
	makeRange := func(start, end, last int) string {
		a, b := time.Duration(tc.Events[start].Time)*time.Microsecond, time.Duration(tc.Events[last].Time)*time.Microsecond
		return fmt.Sprintf("%d:%d:%d:%d:%v-%v", start, end, a, b, a, b)
	}
	var ranges []string
	start := 0
	for start < len(sizes) {
		end := start
		measured := required
		seen := map[int]bool{}
		for end < len(sizes) {
			ev := tc.Events[end]
			measured += sizes[end]
			for _, id := range append(references(ev.Stack), references(ev.End)...) {
				if !seen[id] {
					measured += frames[id-1]
					seen[id] = true
				}
			}
			end++
			if measured >= tc.Limit {
				break
			}
		}
		if measured < tc.Limit {
			break
		}
		ranges = append(ranges, makeRange(start, end, end-1))
		start = end
	}
	if len(ranges) <= 1 {
		return "ranges|"
	}
	last := len(sizes) - 1
	if start < last {
		ranges = append(ranges, makeRange(start, last, last))
	}
	return "ranges|" + strings.Join(ranges, ";")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		mandatory := traceData{Frames: map[string]frame{}, Unit: "ns"}
		frames := [2]frame{{Name: tc.Frames[0]}, {Name: tc.Frames[1], Parent: 1}}
		if tc.Required != 0 {
			mandatory.Events = []*event{{Name: "required", Phase: "M", Time: -51, Stack: tc.Required}}
			for _, id := range references(tc.Required) {
				mandatory.Frames[fmt.Sprint(id)] = frames[id-1]
			}
		}
		required := encodedLength(mandatory)
		frameBytes := [2]int{16 + len(tc.Frames[0]), 27 + len(tc.Frames[1])}
		fmt.Fprintf(&input, "%d %d %d %d", tc.Limit, required, frameBytes[0], frameBytes[1])
		sizes := make([]int, len(tc.Events))
		for i, ev := range tc.Events {
			sizes[i] = encodedLength(ev) + 1
			fmt.Fprintf(&input, " %d %d %d %d", ev.Time, sizes[i], ev.Stack, ev.End)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc, sizes, frameBytes, required)
		cases = append(cases, tc)
	}
	for _, limit := range []int{-1, 0, 100, 150, 220, 1000} {
		for length := range 7 {
			events := make([]event, length)
			for i := range events {
				events[i] = event{Name: "a", Phase: "I", Time: i - 2, Stack: i % 4, End: (i + 1) % 4}
			}
			add(testCase{Limit: limit, Events: events, Frames: [2]string{"a", "b"}, Required: length % 4})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Limit: random.IntN(550) - 10, Required: random.IntN(4), Events: make([]event, random.IntN(9)),
				Frames: [2]string{"main.fn", "main.other\""}}
			for i := range tc.Events {
				tc.Events[i] = event{Name: strings.Repeat("x", random.IntN(20)), Phase: "I", Time: random.IntN(1000) - 500,
					PID: random.Uint64(), TID: random.Uint64(), Stack: random.IntN(4), End: random.IntN(4)}
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-splitting", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-splitting-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_SPLIT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/splitting/testdata/splitting_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanSplitting", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched trace splitting on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
