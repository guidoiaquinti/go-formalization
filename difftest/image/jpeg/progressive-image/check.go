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
	N, W, H, MaxH, MaxV, Layout, Mask, Flex, Seed int
	Want                                          string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", tc.N, tc.W, tc.H,
			tc.MaxH, tc.MaxV, tc.Layout, tc.Mask, tc.Flex, tc.Seed)
		cases = append(cases, tc)
	}
	for _, n := range []int{1, 3, 4} {
		for _, size := range []int{0, 1, 7, 8, 9, 16, 17, 25} {
			for _, mask := range []int{0, 1, 5, 15} {
				for flex := range 2 {
					add(testCase{N: n, W: size, H: size, MaxH: 2, MaxV: 2, Layout: 6, Mask: mask, Flex: flex, Seed: 127})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := []int{1, 3, 4}[random.IntN(3)]
			add(testCase{N: n, W: 1 + random.IntN(8), H: 1 + random.IntN(8),
				MaxH: 1 + random.IntN(2), MaxV: 1 + random.IntN(2), Layout: []int{0, 6, 8, 14}[random.IntN(4)],
				Mask: random.IntN(1 << n), Flex: random.IntN(2), Seed: random.IntN(65536)})
		}
	}
	for i, got := range check.LeanRows("godiff-jpeg-progressive-image", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-jpeg-progressive-image-*.json")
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
	if err := os.Setenv("GOLEAN_JPEG_PROGRESSIVE_IMAGE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/progressive-image/testdata/progressive_image_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGProgressiveImage", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG progressive reconstruction on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
