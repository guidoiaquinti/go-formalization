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
	CB, Depth, PLen, TLen, Capacity, Seed, Corrupt, Size, Mode, Fast int
	Want                                                             string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d\n", tc.CB, tc.Depth, tc.PLen, tc.TLen, tc.Capacity, tc.Seed, tc.Corrupt, tc.Size, tc.Mode, tc.Fast)
		cases = append(cases, tc)
	}
	for cb := range 16 {
		for _, length := range []int{0, 2, 3, 6, 9, 256, 257, 768} {
			add(testCase{CB: cb, Depth: 8, PLen: length, TLen: length, Capacity: length + 4, Seed: 240, Size: []int{0, 1, 256, 257}[cb%4], Mode: 1, Fast: -1})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cb := random.IntN(16)
			tlen := []int{0, 1, 2, 3, 6, 257}[random.IntN(6)]
			plen := random.IntN(14)
			capacity := random.IntN(19)
			if random.IntN(2) == 0 {
				capacity = max(plen, tlen) + 5
			}
			add(testCase{CB: cb, Depth: []int{1, 2, 4, 8, 16}[random.IntN(5)], PLen: plen, TLen: tlen, Capacity: capacity,
				Seed: random.IntN(256), Corrupt: random.IntN(2), Size: random.IntN(8), Mode: random.IntN(2), Fast: random.IntN(3) - 1})
		}
	}
	for i, got := range check.LeanRows("godiff-png-palette", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-palette-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_PALETTE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/palette/testdata/palette_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGPalette", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG palette, transparency and opacity checks on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
