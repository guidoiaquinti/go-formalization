package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const chunk = 10 << 20

func spec(size, count uint64) int {
	hi, lo := bits.Mul64(size, count)
	switch {
	case count > math.MaxInt || hi != 0:
		return -1
	case lo <= chunk:
		return int(count)
	default:
		return int(max(1, chunk/size))
	}
}

func run() error {
	const dir = "difftest/internal/saferio/slice-cap/testdata/"
	var input, goInput bytes.Buffer
	var expected []int
	appendCase := func(generic bool, size, count uint64) {
		tag := 0
		if generic {
			tag = 1
		}
		want := spec(size, count)
		fmt.Fprintln(&input, tag, strconv.IntSize, size, count)
		fmt.Fprintln(&goInput, generic, size, count, want)
		expected = append(expected, want)
	}
	smallGenericSizes := []uint64{0, 1, 3, 8}
	genericSizes := append(smallGenericSizes, chunk+1)
	for _, size := range []uint64{0, 1, 3, 8, chunk - 1, chunk, chunk + 1, 1 << 32, math.MaxUint64} {
		counts := []uint64{0, 1, 2, math.MaxInt - 1, math.MaxInt, uint64(math.MaxInt) + 1, math.MaxUint64}
		if size > 0 {
			counts = append(counts, chunk/size, chunk/size+1, math.MaxUint64/size)
			if size > 1 {
				counts = append(counts, math.MaxUint64/size+1)
			}
		}
		for _, count := range counts {
			appendCase(false, size, count)
			for _, genericSize := range genericSizes {
				if size == genericSize {
					appendCase(true, size, count)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			size, count := random.Uint64(), random.Uint64()
			genericSize, genericCount := smallGenericSizes[i%len(smallGenericSizes)], count
			if i%2 == 0 {
				size, count = random.Uint64N(1<<32), random.Uint64N(1<<32)
				genericCount = random.Uint64N(2 * chunk)
			}
			appendCase(false, size, count)
			appendCase(true, genericSize, genericCount)
		}
	}
	for i, got := range check.LeanRows("godiff-internal-saferio-slice-cap", len(expected), &input) {
		if got != strconv.Itoa(expected[i]) {
			return fmt.Errorf("row %d: Lean returned %q, want %d", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-saferio-slice-cap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SAFERIO_SLICE_CAP_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("internal/saferio", "TestGoLeanSliceCap", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean capacity profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
