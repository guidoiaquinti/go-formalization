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
	Mode, Seed, Width, Height, Components, Failure, Prefailed, BitCount, Buffered int
	Want                                                                          string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", tc.Mode, tc.Seed, tc.Width, tc.Height, tc.Components, tc.Failure, tc.Prefailed, tc.BitCount, tc.Buffered)
		cases = append(cases, tc)
	}
	for mode := range 7 {
		for _, components := range []int{1, 3} {
			for failure := range 5 {
				add(testCase{Mode: mode, Seed: 255, Width: 65537, Height: -1, Components: components, Failure: failure, BitCount: 8})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Mode: random.IntN(6), Seed: random.IntN(256), Width: int(int32(random.Uint32())), Height: int(int32(random.Uint32())),
				Components: 1 + 2*random.IntN(2), Failure: random.IntN(13), BitCount: random.IntN(17), Buffered: random.IntN(8)}
			if random.IntN(7) == 0 {
				tc.Prefailed = 1
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-writer-markers", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-writer-markers-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_WRITER_MARKERS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/writer-markers/testdata/writer_markers_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGWriterMarkers", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG marker output, bit stuffing and Huffman tables on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
