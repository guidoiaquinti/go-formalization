package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	W, H, X, Y, Seed, Subsample int
	A, B                        int32
	Want                        string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.W, tc.H, tc.X, tc.Y, tc.Seed, tc.Subsample, tc.A, tc.B)
		cases = append(cases, tc)
	}
	for _, a := range []int32{math.MinInt32, -13, -1, 0, 1, 13, math.MaxInt32} {
		for _, b := range []int32{1, 2, 3, math.MaxInt32} {
			add(testCase{W: 1, H: 1, X: 7, Y: 7, Seed: 240, Subsample: 1, A: a, B: b})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			w, h := 1+random.IntN(10), 1+random.IntN(10)
			add(testCase{W: w, H: h, X: random.IntN(w + 8), Y: random.IntN(h + 8), Seed: random.IntN(256),
				Subsample: random.IntN(2), A: int32(random.Uint32()), B: 1 + random.Int32N(math.MaxInt32)})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-block-input", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-block-input-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_BLOCK_INPUT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/block-input/testdata/block_input_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGBlockInput", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG block input and scaling on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
