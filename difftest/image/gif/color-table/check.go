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

type colorCase struct{ Tag, R, G, B int }
type testCase struct {
	Input, Size, Transparent, Changed int
	Palette                           []colorCase
	Want                              string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d", tc.Input, tc.Size, tc.Transparent, tc.Changed)
		for _, c := range tc.Palette {
			fmt.Fprintf(&input, " %d %d %d %d", c.Tag, c.R, c.G, c.B)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for _, input := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, 255, 256, 257, math.MaxInt} {
		for _, size := range []int{-1, 0, 1, 7, 8} {
			add(testCase{Input: input, Size: size, Transparent: 0, Changed: 0, Palette: []colorCase{{0, 1, 2, 3}, {1, 0xff00, 0x1234, 0xff}, {2, 0, 0, 0}}})
			add(testCase{Input: input, Size: size, Transparent: -1, Changed: -1, Palette: []colorCase{{0, 1, 2, 3}, {1, 0xff00, 0x1234, 0xff}}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Input: int(random.Uint64()), Size: random.IntN(5) - 1, Transparent: -1, Changed: -1}
			tc.Palette = make([]colorCase, random.IntN(9))
			for i := range tc.Palette {
				tag := random.IntN(8)
				switch tag {
				case 0:
					tc.Palette[i] = colorCase{Tag: 2}
				case 1, 2, 3:
					tc.Palette[i] = colorCase{0, random.IntN(256), random.IntN(256), random.IntN(256)}
				default:
					tc.Palette[i] = colorCase{1, random.IntN(65536), random.IntN(65536), random.IntN(65536)}
				}
			}
			tc.Transparent = random.IntN(len(tc.Palette)+1) - 1
			tc.Changed = random.IntN(len(tc.Palette)+1) - 1
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-gif-color-table", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-color-table-*.json")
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
	if err := os.Setenv("GOLEAN_GIF_COLOR_TABLE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/color-table/testdata/color_table_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFColorTable", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF color table checks on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
