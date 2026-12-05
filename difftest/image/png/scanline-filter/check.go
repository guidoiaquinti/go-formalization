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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Value, A, B, C, BPP int
	Current, Previous   []byte
	Want                string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", strconv.IntSize, tc.Value, tc.A, tc.B, tc.C, tc.BPP, len(tc.Current))
		for _, row := range [][]byte{tc.Current, tc.Previous} {
			for _, b := range row {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	add(testCase{A: 1, B: 4, C: 3})
	for a := range 256 {
		add(testCase{A: a, B: 255 - a, C: 127, BPP: 1, Current: []byte{byte(a)}, Previous: []byte{byte(255 - a)}, Value: a - 128})
	}
	for _, v := range []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt} {
		add(testCase{Value: v})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			bpp := 1 + random.IntN(8)
			size := bpp + random.IntN(17)
			tc := testCase{Value: int(random.Uint64()), A: random.IntN(256), B: random.IntN(256), C: random.IntN(256),
				BPP: bpp, Current: make([]byte, size), Previous: make([]byte, size)}
			for i := range tc.Current {
				tc.Current[i], tc.Previous[i] = byte(random.Uint32()), byte(random.Uint32())
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-png-scanline-filter", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-scanline-filter-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_SCANLINE_FILTER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/scanline-filter/testdata/scanline_filter_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGScanlineFilter", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG scanline filter results on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
