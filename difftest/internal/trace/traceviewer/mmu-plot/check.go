package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Fail, Mut, Zero, Full bool
	Span, Min, Max        int64
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	add := func(tc testCase) {
		tc.Min = 1
		if tc.Zero {
			tc.Min = 1e9
		}
		tc.Max = min(tc.Span, tc.Min*1e6)
		fmt.Fprintf(&input, "%d %d %d %d %d\n", bit(tc.Fail), bit(tc.Mut), bit(tc.Zero), tc.Span, bit(tc.Full))
		cases = append(cases, tc)
	}
	for _, span := range []int64{1000, 1e6 - 1, 1e6, 1e9, 2e9} {
		for _, zero := range []bool{false, true} {
			for _, mut := range []bool{false, true} {
				add(testCase{Span: span, Zero: zero, Mut: mut, Full: true})
			}
		}
	}
	add(testCase{Span: 1e9, Fail: true})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{Span: 1000 + random.Int64N(2e9), Zero: random.IntN(2) == 0, Mut: random.IntN(2) == 0})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-mmu-plot", len(cases), &input) {
		tc := cases[i]
		if tc.Fail {
			if got != "500" {
				return fmt.Errorf("case %d: got %q, want lookup failure", i, got)
			}
			continue
		}
		q := 0
		if tc.Mut {
			q = 4
		}
		fields := strings.Fields(got)
		if len(fields) != 4+100*bit(tc.Full) || strings.Join(fields[:4], " ") != fmt.Sprintf("%d %d 100 %d", tc.Min, tc.Max, q) {
			return fmt.Errorf("case %d: unexpected summary %q", i, got)
		}
		for j, field := range fields[4:] {
			window, err := strconv.ParseInt(field, 10, 64)
			lo, hi := math.Log(float64(tc.Min)), math.Log(float64(tc.Max))
			want := int64(math.Exp(float64(j)/99*(hi-lo) + lo))
			if err != nil || window < want-1 || window > want+1 {
				return fmt.Errorf("case %d sample %d: got %q, want %d ± 1", i, j, field, want)
			}
		}
	}
	file, err := os.CreateTemp("", "golean-traceviewer-mmu-plot-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MMU_PLOT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/mmu-plot/testdata/mmu_plot_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMMUPlot", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched MMU plot checks on %d requests\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
