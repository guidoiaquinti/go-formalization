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
	W, H, CB, Depth, Pass, Interlaced, Transparent int
	Data                                           []byte
	Want                                           string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", tc.W, tc.H, tc.CB, tc.Depth, tc.Pass, tc.Interlaced, tc.Transparent)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	depths := []int{0, 1, 2, 4, 8, 8, 8, 1, 2, 4, 8, 8, 16, 16, 16, 16}
	bits := []int{0, 1, 2, 4, 8, 16, 24, 1, 2, 4, 8, 32, 16, 32, 48, 64}
	passes := [][4]int{{8, 8, 0, 0}, {8, 8, 4, 0}, {4, 8, 0, 4}, {4, 4, 2, 0}, {2, 4, 0, 2}, {2, 2, 1, 0}, {1, 2, 0, 1}}
	makeRows := func(tc testCase, method int, random *rand.Rand) testCase {
		w, h := tc.W, tc.H
		if tc.Interlaced == 1 {
			g := passes[tc.Pass]
			w = (w + g[0] - 1 - g[2]) / g[0]
			h = (h + g[1] - 1 - g[3]) / g[1]
		}
		if w == 0 || h == 0 {
			return tc
		}
		for range h {
			tc.Data = append(tc.Data, byte(method))
			for range (bits[tc.CB]*w + 7) / 8 {
				value := byte(1)
				if random != nil {
					value = byte(random.Uint32())
				}
				tc.Data = append(tc.Data, value)
			}
		}
		return tc
	}
	for cb := 1; cb <= 15; cb++ {
		for pass := range 7 {
			add(makeRows(testCase{W: 9, H: 9, CB: cb, Depth: depths[cb], Pass: pass, Interlaced: 1, Transparent: 1}, pass%5, nil))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cb := 1 + random.IntN(15)
			tc := makeRows(testCase{W: 1 + random.IntN(7), H: 1 + random.IntN(7), CB: cb, Depth: depths[cb],
				Pass: random.IntN(7), Interlaced: random.IntN(2), Transparent: random.IntN(2)}, random.IntN(6), random)
			if random.IntN(6) == 0 {
				tc.Data = tc.Data[:random.IntN(len(tc.Data)+1)]
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-png-image-pass", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-image-pass-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_IMAGE_PASS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/image-pass/testdata/image_pass_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGImagePass", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG scanline reconstruction and Adam7 merging on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
