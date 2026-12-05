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

var names = [...]string{"", "a", "ab", "bc", "c", "main", "trace.go"}

type frame struct {
	PC, Line       uint64
	File, Function int
}

type record struct {
	Frames []frame
	Count  uint64
	Time   int64
}

type testCase struct {
	Records []record
	Want    string
}

func spec(records []record) string {
	functions := map[string]int{}
	locations := map[uint64]int{}
	var funcs, locs, samples []string
	for _, r := range records {
		var stack []string
		for _, f := range r.Frames {
			id, exists := locations[f.PC]
			if !exists {
				file, fn := names[f.File], names[f.Function]
				key := file + fn
				if _, exists := functions[key]; !exists {
					functions[key] = len(functions) + 1
					funcs = append(funcs, fmt.Sprintf("%d:%s:%s", functions[key], file, fn))
				}
				id = len(locations) + 1
				locations[f.PC] = id
				locs = append(locs, fmt.Sprintf("%d:%d:%d:%d", id, f.PC, functions[key], int64(f.Line)))
			}
			stack = append(stack, strconv.Itoa(id))
		}
		samples = append(samples, fmt.Sprintf("%d:%d:%s", int64(r.Count), r.Time, strings.Join(stack, ",")))
	}
	return "1:trace:count|contentions:count;delay:nanoseconds|" + strings.Join(funcs, ";") +
		"|" + strings.Join(locs, ";") + "|" + strings.Join(samples, ";")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(records []record) {
		fmt.Fprint(&input, len(records))
		for _, r := range records {
			fmt.Fprintf(&input, " %d %d %d", r.Count, r.Time, len(r.Frames))
			for _, f := range r.Frames {
				fmt.Fprintf(&input, " %d %d %d %d", f.PC, f.File, f.Function, f.Line)
			}
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Records: records, Want: spec(records)})
	}
	add(nil)
	add([]record{{Count: math.MaxUint64, Time: math.MinInt64}})
	add([]record{{Frames: []frame{{PC: 1, File: 1, Function: 3}, {PC: 2, File: 2, Function: 4}}}})
	add([]record{{Frames: []frame{{PC: 0, Line: math.MaxUint64}, {PC: 0, Line: 3, File: 1}}}, {Frames: []frame{{PC: 0}}}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			records := make([]record, random.IntN(5))
			for j := range records {
				stack := make([]frame, random.IntN(5))
				for k := range stack {
					pc := random.Uint64()
					if i%2 == 0 {
						pc %= 5
					}
					stack[k] = frame{PC: pc, Line: random.Uint64(), File: random.IntN(len(names)), Function: random.IntN(len(names))}
				}
				records[j] = record{Frames: stack, Count: random.Uint64(), Time: int64(random.Uint64())}
			}
			add(records)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-build-profile", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-build-profile-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_PROFILE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/build-profile/testdata/build_profile_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanBuildProfile", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched profile assembly on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
