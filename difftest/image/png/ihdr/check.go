package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Length                                                                  int
	W, H                                                                    uint32
	Depth, Color, Compression, Filter, Interlace, Count, Corrupt, CB, Level int
	Want                                                                    string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d\n", strconv.IntSize, tc.Length, tc.W, tc.H, tc.Depth, tc.Color, tc.Compression, tc.Filter, tc.Interlace, tc.Count, tc.Corrupt, tc.CB, tc.Level)
		cases = append(cases, tc)
	}
	for _, depth := range []int{0, 1, 2, 4, 8, 16} {
		for color := range 8 {
			add(testCase{Length: 13, W: 1, H: 3, Depth: depth, Color: color, Count: 17, CB: color, Level: color - 4})
		}
	}
	for _, dim := range []uint32{0, 1, 1 << 30, 1<<31 - 1, 1 << 31, 1<<32 - 1} {
		add(testCase{Length: 13, W: dim, H: dim, Depth: 8, Color: 6, Count: 17, CB: 15})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Length: 13, W: random.Uint32(), H: random.Uint32(), Depth: []int{1, 2, 4, 8, 16}[random.IntN(5)],
				Color: random.IntN(8), Interlace: random.IntN(2), Count: 18, CB: random.IntN(18), Level: random.IntN(10) - 5}
			if random.IntN(2) == 0 {
				tc.W, tc.H = 1+random.Uint32()%40, 1+random.Uint32()%40
			}
			switch random.IntN(8) {
			case 0:
				tc.Length = 12
			case 1:
				tc.Compression = 1
			case 2:
				tc.Filter = 1
			case 3:
				tc.Interlace = 2
			case 4:
				tc.Count = random.IntN(18)
			case 5:
				tc.Corrupt = 1
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-png-ihdr", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-ihdr-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_IHDR_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/ihdr/testdata/ihdr_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGIHDR", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG IHDR and color layout checks on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
