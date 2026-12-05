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

var colors = [...]string{
	"thread_state_uninterruptible", "thread_state_iowait", "thread_state_running", "thread_state_runnable",
	"thread_state_unknown", "light_memory_dump", "background_memory_dump", "detailed_memory_dump", "good", "bad",
	"terrible", "olive", "rail_response", "rail_animation", "rail_idle", "rail_load", "heap_dump_child_node_arrow",
	"cq_build_running", "cq_build_passed", "cq_build_failed", "cq_build_abandoned", "cq_build_attempt_runnig", "cq_build_attempt_passed",
}

type testCase struct {
	Lo, Hi, Start, Duration   int64
	Resource, Sequence, Color uint64
	Stack, Ending, Arg, Rule  int
	Name                      []byte
	Want                      string
}

type event struct {
	Name               []byte
	Phase              string
	Time, Duration     int64
	PID, TID, ID       uint64
	Stack, Ending, Arg int
	Category, Scope    []byte
	Color              string
}

func text(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func render(e event) string {
	return fmt.Sprintf("%s:%s:%d:%d:%d:%d:%d:%d:%d:%d:%s:%s:%s", text(e.Name), e.Phase,
		math.Float64bits(float64(e.Time)/1000), math.Float64bits(float64(e.Duration)/1000),
		e.PID, e.TID, e.ID, e.Stack, e.Ending, e.Arg, text(e.Category), text(e.Scope), e.Color)
}

func spec(tc testCase) string {
	contains := func(t int64) bool { return t >= tc.Lo && t <= tc.Hi }
	visible := contains(tc.Start) || contains(tc.Start+tc.Duration)
	pass := tc.Rule != 2
	filter := tc.Rule != 0
	color := colors[tc.Resource%uint64(len(colors))]
	complete := func(pid uint64, c string) string {
		return render(event{Name: tc.Name, Phase: "X", Time: tc.Start, Duration: tc.Duration, PID: pid, TID: tc.Resource,
			Stack: tc.Stack, Ending: tc.Ending, Arg: tc.Arg + 1, Color: c})
	}
	internal, regular, task, async, instant := "-", "-", "-", "", "-"
	id := tc.Sequence
	if visible {
		internal, task = complete(7, "explicit"), complete(2, color)
		if pass {
			regular = complete(0, "")
			id++
			c := ""
			if tc.Color != 0 {
				c = colors[tc.Color%uint64(len(colors))]
			}
			begin := event{Name: tc.Name, Phase: "b", Time: tc.Start, TID: tc.Resource, ID: id, Stack: tc.Stack,
				Category: []byte("c"), Scope: []byte("s"), Color: c}
			end := begin
			end.Phase, end.Time, end.Stack, end.Arg = "e", tc.Start+tc.Duration, tc.Ending, tc.Arg+1
			async = render(begin) + ";" + render(end)
		}
	}
	if contains(tc.Start) && pass {
		instant = render(event{Name: tc.Name, Phase: "I", Time: tc.Start, TID: tc.Resource, Stack: tc.Stack, Arg: tc.Arg + 1,
			Category: []byte("c"), Scope: []byte("t")})
	}
	return fmt.Sprintf("%s|%s|%t:%s|%s|%t:%d:%s|%t:%s", color, internal, filter, regular, task,
		visible && filter, id, async, contains(tc.Start) && filter, instant)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d", tc.Lo, tc.Hi, tc.Start, tc.Duration,
			tc.Resource, tc.Stack, tc.Ending, tc.Arg+1, tc.Sequence, tc.Color, tc.Rule)
		for _, b := range tc.Name {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for i := range len(colors) {
		for rule := range 3 {
			add(testCase{Lo: -1, Hi: 1, Start: -2, Duration: 2, Resource: uint64(i), Color: uint64(i), Rule: rule, Sequence: math.MaxUint64})
			add(testCase{Lo: -1, Hi: 1, Start: math.MaxInt64, Duration: math.MinInt64, Resource: uint64(i + len(colors)), Rule: rule, Name: []byte{0, 255}})
			add(testCase{Lo: 0, Hi: 1, Start: -3, Duration: 5, Resource: uint64(i), Rule: rule})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			a, b := int64(random.Uint64()), int64(random.Uint64())
			tc := testCase{Lo: min(a, b), Hi: max(a, b), Start: int64(random.Uint64()), Duration: int64(random.Uint64()),
				Resource: random.Uint64(), Sequence: random.Uint64(), Color: random.Uint64(), Stack: int(random.Uint64()),
				Ending: int(random.Uint64()), Arg: random.IntN(2), Rule: random.IntN(3), Name: []byte{byte(random.Uint32())}}
			if i%2 == 0 {
				tc.Start = tc.Lo
			}
			if i%3 == 0 {
				tc.Color = 0
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-slices", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-slices-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_SLICE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/slices/testdata/slices_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanSlices", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched slice, instant, and color behavior on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
