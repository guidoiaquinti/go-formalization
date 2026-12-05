package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Mode, Seed, Width, Height, Quality, Failure, Prefailed int
	Want                                                   string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", tc.Mode, tc.Seed, tc.Width,
			tc.Height, tc.Quality, tc.Failure, tc.Prefailed)
		cases = append(cases, tc)
	}
	for mode := range 4 {
		for _, size := range []int{0, 1, 7, 8, 9, 15, 16, 17, 25, 33} {
			for _, failure := range []int{0, 1, 2, 4, 12} {
				add(testCase{Mode: mode, Seed: 127, Width: size, Height: size, Failure: failure})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{Mode: random.IntN(4), Seed: random.IntN(256), Width: 1 + random.IntN(9),
				Height: 1 + random.IntN(9), Quality: random.IntN(255), Failure: random.IntN(12),
				Prefailed: random.IntN(10) / 9})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-write-scan", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-write-scan-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_WRITE_SCAN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/write-scan/testdata/write_scan_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGWriteScan", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG scan output on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
