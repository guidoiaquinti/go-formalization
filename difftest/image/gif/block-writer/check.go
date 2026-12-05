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
	Size, Seed, Failure, Prefailed, Single int
	Want                                   string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", tc.Size, tc.Seed, tc.Failure, tc.Prefailed, tc.Single)
		cases = append(cases, tc)
	}
	for _, size := range []int{0, 1, 253, 254, 255, 256, 509, 510, 511} {
		for failure := range 5 {
			add(testCase{Size: size, Seed: 17, Failure: failure})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			prefailed := 0
			if random.IntN(10) == 0 {
				prefailed = 1
			}
			add(testCase{Size: random.IntN(21), Seed: random.IntN(256), Failure: random.IntN(4), Prefailed: prefailed, Single: random.IntN(2)})
		}
	}
	for i, got := range check.LeanRows("godiff-gif-block-writer", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-block-writer-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_BLOCK_WRITER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/block-writer/testdata/block_writer_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFBlockWriter", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF block writer output and errors on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
