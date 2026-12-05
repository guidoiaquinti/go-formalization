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

type frame struct {
	PC    uint64
	Label int
	Line  uint64
}

type testCase struct {
	Next   int
	Stacks [3][]frame
	Want   string
}

func spec(tc testCase) string {
	type key struct {
		parent int
		pc     uint64
	}
	tree := make(map[key]int)
	parents := map[int]int{-1: -2}
	next := tc.Next
	var frames []string
	var ids [3]int
	for i, stack := range tc.Stacks {
		parent := 0
		for j := len(stack) - 1; j >= 0; j-- {
			f := stack[j]
			index := key{parent, f.PC}
			id, ok := tree[index]
			if !ok {
				next++
				id = next
				tree[index] = id
				parents[id] = parent
				frames = append(frames, fmt.Sprintf("%d:%d:fn%d:%d", id, parent, f.Label, f.Line))
			}
			parent = id
		}
		ids[i] = parent
	}
	walk := func(id int) string {
		var chain []string
		for id != 0 {
			parent, ok := parents[id]
			if !ok {
				break
			}
			chain = append(chain, strconv.Itoa(id))
			id = parent
		}
		return strings.Join(chain, ",")
	}
	return fmt.Sprintf("%d %d %d %d|%s|%s;%s;%s;%s;%s", ids[0], ids[1], ids[2], next,
		strings.Join(frames, ";"), walk(ids[0]), walk(ids[1]), walk(ids[2]), walk(-1), walk(0))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d", tc.Next, len(tc.Stacks[0]), len(tc.Stacks[1]))
		for _, stack := range tc.Stacks {
			for _, f := range stack {
				fmt.Fprintf(&input, " %d %d %d", f.PC, f.Label, f.Line)
			}
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	add(testCase{})
	add(testCase{Next: 5, Stacks: [3][]frame{{{0, 1, math.MaxUint64}, {math.MaxUint64, 2, 1}}, {{1, 3, 7}, {math.MaxUint64, 4, 8}}, {{0, 9, 10}, {math.MaxUint64, 5, 11}}}})
	add(testCase{Stacks: [3][]frame{{{0, 1, 1}}, {{0, 2, 2}, {0, 3, 3}}, {{0, 4, 4}}}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			tc := testCase{Next: random.IntN(31)}
			for j := range tc.Stacks {
				prefix := make([]frame, random.IntN(6))
				for k := range prefix {
					pc := random.Uint64()
					if i%2 == 0 {
						pc %= 4
					}
					prefix[k] = frame{pc, int(random.Uint64()), random.Uint64()}
				}
				tc.Stacks[j] = prefix
				if j > 0 && len(tc.Stacks[0]) > 0 {
					suffix := tc.Stacks[0][random.IntN(len(tc.Stacks[0])+1):]
					tc.Stacks[j] = append(prefix, suffix...)
				}
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-stack-frames", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-stack-frames-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_STACK_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/stack-frames/testdata/stack_frames_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanStackFrames", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched stack interning and traversal on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
