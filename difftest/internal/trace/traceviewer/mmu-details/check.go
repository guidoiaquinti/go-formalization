package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Window string
	Fail   bool
	Want   string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(window string, fail bool) {
		fmt.Fprint(&input, map[bool]int{false: 0, true: 1}[fail])
		for _, b := range []byte(window) {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc := testCase{Window: window, Fail: fail, Want: "200|null"}
		value, err := strconv.ParseUint(window, 10, 64)
		switch {
		case fail:
			tc.Want = "500"
		case err != nil:
			tc.Want = "400"
		case int64(value) >= 1000000:
			stop := strconv.FormatFloat(float64(int64(value)+1000000)/1e6, 'g', -1, 64)
			tc.Want = "200|1000000|0|/trace?view=proc&start=3&end=5#1:" + stop
		}
		cases = append(cases, tc)
	}
	for _, window := range []string{"", "+1", "-1", "0", "001000000", "1000000", "9223372036854775807", "9223372036854775808", "18446744073709551615", "18446744073709551616"} {
		add(window, false)
		add(window, true)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			window := strconv.FormatUint(random.Uint64()|(1<<20), 10)
			if random.IntN(2) == 0 {
				window += "x"
			}
			add(window, random.IntN(5) == 0)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-mmu-details", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-traceviewer-mmu-details-*.json")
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
	if err := os.Setenv("GOLEAN_MMU_DETAILS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/mmu-details/testdata/mmu_details_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMMUDetails", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched MMU detail results on %d requests\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
