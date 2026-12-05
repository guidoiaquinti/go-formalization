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
	Mode, Seed, Table, Previous, Quality, Buffered, Failure, Prefailed int
	Want                                                               string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.Mode, tc.Seed, tc.Table,
			tc.Previous, tc.Quality, tc.Buffered, tc.Failure, tc.Prefailed)
		cases = append(cases, tc)
	}
	for table := range 2 {
		for mode := range 4 {
			for _, seed := range []int{0, 1, 63, 127, 128, 129, 255} {
				for _, quality := range []int{0, 254} {
					add(testCase{Mode: mode, Seed: seed, Table: table, Quality: quality, Buffered: 7})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{Mode: random.IntN(4), Seed: random.IntN(1 << 24), Table: random.IntN(2),
				Previous: random.IntN(2048) - 1024, Quality: random.IntN(255), Buffered: random.IntN(8),
				Failure: random.IntN(30), Prefailed: random.IntN(8) / 7})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-write-block", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-write-block-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_WRITE_BLOCK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/write-block/testdata/write_block_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGWriteBlock", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG block output on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
