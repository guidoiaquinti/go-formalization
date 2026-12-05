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
	Mode, Table, Run, Value, Seed, Buffered, Failure, Prefailed int
	Want                                                        string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.Mode, tc.Table, tc.Run, tc.Value,
			tc.Seed, tc.Buffered, tc.Failure, tc.Prefailed)
		cases = append(cases, tc)
	}
	for table := range 4 {
		maxSymbol := 11
		if table%2 == 1 {
			maxSymbol = 250
		}
		for symbol := 0; symbol <= maxSymbol; symbol++ {
			add(testCase{Table: table, Value: symbol, Seed: 127, Buffered: 7})
		}
		for _, value := range []int{0, 1, -1, 255, -255, 256, -256, 511, -511, 1023, -1023} {
			for failure := range 4 {
				run := 15 * (table % 2)
				add(testCase{Mode: 1, Table: table, Run: run, Value: value, Seed: 127, Buffered: 7, Failure: failure})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Table: random.IntN(4), Seed: random.IntN(128), Buffered: random.IntN(8),
				Failure: random.IntN(6), Prefailed: random.IntN(8) / 7}
			if tc.Table%2 == 0 {
				tc.Value = random.IntN(12)
				add(tc)
				tc.Value = random.IntN(4095) - 2047
			} else {
				tc.Value = random.IntN(251)
				add(tc)
				tc.Value = random.IntN(2047) - 1023
				tc.Run = random.IntN(16)
			}
			tc.Mode = 1
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-huffman-output", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-huffman-output-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_HUFFMAN_OUTPUT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/huffman-output/testdata/huffman_output_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGHuffmanOutput", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG Huffman symbol and amplitude output on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
