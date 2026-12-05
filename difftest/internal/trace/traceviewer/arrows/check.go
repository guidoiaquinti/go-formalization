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
	Lo, Hi, Start, Stop               int64
	Sequence, Section, Source, Target uint64
	Stack, Rule                       int
	Name                              []byte
}

func spec(tc testCase) string {
	name := make([]string, len(tc.Name))
	for i, b := range tc.Name {
		name[i] = strconv.Itoa(int(b))
	}
	n := strings.Join(name, ",")
	start, stop := math.Float64bits(float64(tc.Start)/1000), math.Float64bits(float64(tc.Stop)/1000)
	inside := tc.Lo <= tc.Start && tc.Start <= tc.Hi && tc.Lo <= tc.Stop && tc.Stop <= tc.Hi
	flow := func(section uint64, allowed bool) string {
		if !inside || !allowed {
			return fmt.Sprintf("%d/", tc.Sequence)
		}
		id := tc.Sequence + 1
		return fmt.Sprintf("%d/%s:115:%d:%d:%d:%d:%d;%s:116:%d:%d:%d:%d:0",
			id, n, start, tc.Source, section, id, tc.Stack, n, stop, tc.Target, section, id)
	}
	var calls string
	if tc.Rule != 0 {
		calls = strconv.FormatUint(tc.Source, 10)
		if tc.Rule != 3 {
			calls += "," + strconv.FormatUint(tc.Target, 10)
		}
	}
	allowed := tc.Rule == 0 || tc.Rule == 1 || tc.Rule == 2 && tc.Source == tc.Target
	return fmt.Sprintf("%d|%d|%s|%s|%s|%s", start, stop, calls, flow(0, allowed), flow(2, true), flow(tc.Section, true))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d", tc.Lo, tc.Hi, tc.Start, tc.Stop,
			tc.Sequence, tc.Section, tc.Source, tc.Target, tc.Stack, tc.Rule)
		for _, b := range tc.Name {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for rule := range 4 {
		for _, times := range [][2]int64{{-1000, 1000}, {-1001, 1000}, {-1000, 1001}, {0, 0}, {math.MinInt64, math.MaxInt64}, {1<<53 - 1, 1<<53 + 1}} {
			add(testCase{-1000, 1000, times[0], times[1], math.MaxUint64, 5, 0, math.MaxUint64, -1, rule, []byte{0, 255}})
			add(testCase{math.MinInt64, math.MaxInt64, times[1], times[0], 0, 3, 5, 5, 1, rule, nil})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			a, b := int64(random.Uint64()), int64(random.Uint64())
			c := testCase{
				Lo: min(a, b), Hi: max(a, b), Start: int64(random.Uint64()), Stop: int64(random.Uint64()),
				Sequence: random.Uint64(), Section: random.Uint64(), Source: random.Uint64(), Target: random.Uint64(),
				Stack: int(random.Uint64()), Rule: random.IntN(4), Name: []byte{byte(random.Uint32()), byte(random.Uint32())},
			}
			if i%2 == 0 {
				c.Start, c.Stop = c.Lo, c.Hi
			}
			if i%3 == 0 {
				c.Target = c.Source
			}
			add(c)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-arrows", len(cases), &input) {
		if want := spec(cases[i]); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-arrows-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_ARROW_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/arrows/testdata/arrows_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanArrows", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched arrow and time conversion behavior on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
