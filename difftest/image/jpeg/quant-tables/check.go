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
	Length, Size, First, Second, Seed int
	Want                              string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", tc.Length, tc.Size, tc.First, tc.Second, tc.Seed)
		cases = append(cases, tc)
	}
	for _, first := range []int{0, 3, 4, 16, 19, 20, 32, 255} {
		for _, length := range []int{0, 1, 2, 64, 65, 66, 128, 129, 130, 194, 258} {
			for _, size := range []int{0, 1, 64, 65, 128, 129, 258} {
				add(testCase{Length: length, Size: size, First: first, Second: 17, Seed: 251})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			first, second := random.IntN(2)*16+random.IntN(4), random.IntN(2)*16+random.IntN(4)
			length := 130 + 64*(first/16+second/16)
			size := length
			switch random.IntN(5) {
			case 0:
				first = random.IntN(256)
			case 1:
				length = random.IntN(length + 1)
			case 2:
				size = random.IntN(size + 1)
			case 3:
				second = random.IntN(256)
			}
			add(testCase{Length: length, Size: size, First: first, Second: second, Seed: random.IntN(256)})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-quant-tables", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-quant-tables-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_QUANT_TABLES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/quant-tables/testdata/quant_tables_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGQuantTables", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG quantization tables on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
