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
	Plane, X, Y, H, V, Seed, Pattern, Quant int
	Want                                    string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.Plane, tc.X, tc.Y,
			tc.H, tc.V, tc.Seed, tc.Pattern, tc.Quant)
		cases = append(cases, tc)
	}
	for plane := range 5 {
		for _, h := range []int{1, 2, 4} {
			for _, v := range []int{1, 2, 3} {
				for pattern := range 3 {
					add(testCase{Plane: plane, X: 1, Y: 1, H: h, V: v, Seed: 127, Pattern: pattern, Quant: 65534})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{Plane: random.IntN(5), X: random.IntN(2), Y: random.IntN(2), H: 1 + random.IntN(3),
				V: 1 + random.IntN(3), Seed: random.IntN(1 << 20), Pattern: random.IntN(3), Quant: random.IntN(65535)})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-reconstruct-block", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-reconstruct-block-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_RECONSTRUCT_BLOCK_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/reconstruct-block/testdata/reconstruct_block_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGReconstructBlock", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG block reconstruction on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
