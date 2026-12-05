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
	Length, N, W, H, Progressive, Baseline, Interval, DC, AC int
	Data                                                     []byte
	Want                                                     string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", tc.Length, tc.N, tc.W, tc.H,
			tc.Progressive, tc.Baseline, tc.Interval, tc.DC, tc.AC)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		cases = append(cases, tc)
	}
	for progressive := range 2 {
		for _, n := range []int{0, 1, 3, 4} {
			for _, end := range []byte{0, 1, 63, 64} {
				for _, restart := range [][]byte{nil, {255, 208}, {0, 255, 208}, {255, 210}} {
					data := append([]byte{1, 1, 0, 0, end, 0, 0}, restart...)
					add(testCase{Length: 6, N: n, W: 17, H: 1, Progressive: progressive, Interval: 1, Data: data})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{N: []int{1, 3, 4}[random.IntN(3)], W: 1 + random.IntN(10),
				H: 1 + random.IntN(9), Progressive: random.IntN(2), Baseline: random.IntN(2),
				DC: []int{0, 1, 2, 16, 17}[random.IntN(5)], AC: []int{0, 1, 17, 32, 240}[random.IntN(5)]}
			count := 1
			if random.IntN(2) == 1 {
				count = tc.N
			}
			tc.Data = []byte{byte(count)}
			for j := range count {
				tc.Data = append(tc.Data, byte(j+1), 0)
			}
			if tc.Progressive == 0 || count > 1 {
				tc.Data = append(tc.Data, 0, 0, 0)
			} else {
				band := [][3]byte{{0, 0, 0}, {0, 0, 16}, {1, 15, 0}, {1, 15, 16}, {5, 40, 33}}[random.IntN(5)]
				tc.Data = append(tc.Data, band[:]...)
			}
			tc.Length = len(tc.Data)
			for range random.IntN(12) {
				tc.Data = append(tc.Data, []byte{0, 255, byte(random.Uint32())}[random.IntN(3)])
			}
			if random.IntN(5) == 0 {
				tc.Data[random.IntN(tc.Length)] = byte(random.Uint32())
			}
			if random.IntN(8) == 0 {
				tc.Data = tc.Data[:random.IntN(len(tc.Data)+1)]
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-scan-decode", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-decode-scan-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_DECODE_SCAN_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/decode-scan/testdata/decode_scan_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGDecodeScan", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG scan decoding on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
