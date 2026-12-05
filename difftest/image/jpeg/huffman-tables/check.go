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
	Length, Size, Header, Shape, Seed, Baseline int
	Want                                        string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", tc.Length, tc.Size, tc.Header, tc.Shape, tc.Seed, tc.Baseline)
		cases = append(cases, tc)
	}
	for _, header := range []int{0, 1, 2, 3, 4, 16, 19, 32} {
		for _, shape := range []int{0, 1, 2, 7, 8, 15, 16, 18, 19} {
			for _, length := range []int{0, 16, 17, 18, 19, 20, 22, 33} {
				for _, size := range []int{0, 16, 17, 18, 19, 22, 33} {
					add(testCase{Length: length, Size: size, Header: header, Shape: shape, Seed: 251, Baseline: 1})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Header: random.IntN(2)*16 + random.IntN(4), Shape: 2 + random.IntN(18),
				Seed: random.IntN(256), Baseline: random.IntN(2)}
			tc.Length = 18 + tc.Seed%2
			switch tc.Shape {
			case 18:
				tc.Length = 22
			case 19:
				tc.Length = 33
			}
			tc.Size = tc.Length
			switch random.IntN(6) {
			case 0:
				tc.Header = random.IntN(256)
			case 1:
				tc.Length = random.IntN(34)
			case 2:
				tc.Size = random.IntN(34)
			case 3:
				tc.Shape = random.IntN(2)
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-huffman-tables", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-huffman-tables-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_HUFFMAN_TABLES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/huffman-tables/testdata/huffman_tables_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGHuffmanTables", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG decoder Huffman tables on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
