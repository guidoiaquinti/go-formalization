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
	W, H, Layout, Entries, Mode, Level int
	Pixels                             []byte
	Want                               string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", tc.W, tc.H, tc.Layout, tc.Entries, tc.Mode, tc.Level)
		for _, b := range tc.Pixels {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for layout := range 5 {
		for _, size := range []int{0, 1, 2, 4, 16, 17, 256} {
			pixelBytes := []int{1, 2, 4, 8, 1}[layout]
			add(testCase{W: 1, H: 1, Layout: layout, Entries: size, Mode: 1, Level: -1, Pixels: bytes.Repeat([]byte{0}, pixelBytes)})
		}
	}
	add(testCase{W: 0, H: 1})
	add(testCase{W: 1, H: 0})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			layout := random.IntN(5)
			w, h := 1+random.IntN(8), 1+random.IntN(6)
			tc := testCase{W: w, H: h, Layout: layout, Mode: random.IntN(2), Level: []int{-1, 0, -2, -3, 4}[random.IntN(5)]}
			stride := []int{1, 2, 4, 8, 1}[layout]
			tc.Pixels = make([]byte, w*h*stride)
			for i := range tc.Pixels {
				tc.Pixels[i] = byte(random.Uint32())
			}
			switch layout {
			case 2, 3:
				if tc.Mode == 0 {
					for i := 0; i < len(tc.Pixels); i += stride {
						tc.Pixels[i+stride-1] = 255
						if layout == 3 {
							tc.Pixels[i+stride-2] = 255
						}
					}
				}
			case 4:
				tc.Entries = []int{1, 2, 3, 4, 7, 16, 17}[random.IntN(7)]
				for i := range tc.Pixels {
					tc.Pixels[i] %= byte(tc.Entries)
				}
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-png-encode", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-encode-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_ENCODE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/encode/testdata/encode_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGEncode", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG encoded metadata and filtered rows on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
