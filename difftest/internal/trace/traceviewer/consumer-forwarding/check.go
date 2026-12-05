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
	Consumer                     int
	Start, Stop                  int64
	Stored, ID                   uint64
	Present, FailInit, FailEvent int
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.Consumer, tc.Start, tc.Stop,
			tc.Stored, tc.ID, tc.Present, tc.FailInit, tc.FailEvent)
		cases = append(cases, tc)
	}
	for flags := range 8 {
		for _, bounds := range [][2]int64{{0, 0}, {math.MinInt64, math.MaxInt64}, {1, -1}} {
			add(testCase{0, bounds[0], bounds[1], math.MaxUint64, 0, flags & 1, (flags >> 1) & 1, (flags >> 2) & 1})
			add(testCase{1, bounds[0], bounds[1], 0, math.MaxUint64, flags & 1, (flags >> 1) & 1, (flags >> 2) & 1})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{random.IntN(2), int64(random.Uint64()), int64(random.Uint64()),
				random.Uint64(), random.Uint64(), random.IntN(2), random.IntN(2), random.IntN(2)})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-consumer-forwarding", len(cases), &input) {
		tc := cases[i]
		init := "-"
		if tc.FailInit == 0 {
			init = fmt.Sprintf("%d:%d:%d:0:0:0", tc.Consumer, tc.Start, tc.Stop)
		}
		if want := fmt.Sprintf("%s|%d|%t|%t", init, tc.ID, tc.FailEvent != 0, tc.FailEvent != 0); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-consumer-forwarding-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_FORWARD_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/consumer-forwarding/testdata/forwarding_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanConsumerForwarding", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched four emitter operations on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
