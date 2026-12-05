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
	Width, Height, Background, Frames, Loops, Size, Missing, Failure, Prefailed int
	Want                                                                        string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", tc.Width, tc.Height, tc.Background, tc.Frames, tc.Loops, tc.Size, tc.Missing, tc.Failure, tc.Prefailed)
		cases = append(cases, tc)
	}
	for _, size := range []int{0, 1, 2, 3, 255, 256, 257} {
		for failure := range 8 {
			add(testCase{Width: 65537, Height: -1, Background: 15, Frames: 2, Loops: 65536, Size: size, Missing: -1, Failure: failure})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(10)
			add(testCase{Width: int(int32(random.Uint32())), Height: int(int32(random.Uint32())),
				Background: random.IntN(256), Frames: random.IntN(4), Loops: random.IntN(70000) - 1000,
				Size: size, Missing: random.IntN(size+2) - 1, Failure: random.IntN(8), Prefailed: random.IntN(2)})
		}
	}
	for i, got := range check.LeanRows("godiff-gif-write-header", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-write-header-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_WRITE_HEADER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/write-header/testdata/write_header_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFWriteHeader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF encoder headers on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
