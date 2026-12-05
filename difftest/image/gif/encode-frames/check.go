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
	Mode, Left, Top, Width, Height, Seed, Transparency, Delay, Disposal int
	Want                                                                string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", tc.Mode, tc.Left, tc.Top, tc.Width, tc.Height, tc.Seed, tc.Transparency, tc.Delay, tc.Disposal)
		cases = append(cases, tc)
	}
	for mode := range 7 {
		for _, width := range []int{0, 1, 7, 9} {
			add(testCase{Mode: mode, Left: 1, Top: 2, Width: width, Height: 2, Transparency: -1, Delay: 1, Disposal: 2})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(testCase{Mode: random.IntN(7), Left: random.IntN(7) - 1, Top: random.IntN(7) - 1,
				Width: random.IntN(5), Height: random.IntN(5), Seed: random.IntN(2), Transparency: random.IntN(3) - 1,
				Delay: random.IntN(100) - 10, Disposal: random.IntN(8)})
		}
	}
	for i, got := range check.LeanRows("godiff-gif-encode-frames", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-encode-frames-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_ENCODE_FRAMES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/encode-frames/testdata/encode_frames_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFEncodeFrames", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF frame encoding on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
