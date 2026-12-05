package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var maximum = big.NewInt(math.MaxInt)

func checked(value *big.Int) int {
	if value.Cmp(maximum) > 0 {
		return -1
	}
	return int(value.Int64())
}

func add(x, y int) int {
	if x < 0 || y < 0 {
		return -1
	}
	return checked(new(big.Int).Add(big.NewInt(int64(x)), big.NewInt(int64(y))))
}

func mul(x, y, z int) int {
	if x < 0 || y < 0 || z < 0 {
		return -1
	}
	xy := new(big.Int).Mul(big.NewInt(int64(x)), big.NewInt(int64(y)))
	if xy.BitLen() > 64 {
		return -1
	}
	return checked(xy.Mul(xy, big.NewInt(int64(z))))
}

func run() error {
	var input, goInput strings.Builder
	var rows []string
	record := func(x, y, z, x0, y0, x1, y1 int) {
		wantAdd, wantMul := add(x, y), mul(x, y, z)
		dx, dy := int(uint(x1)-uint(x0)), int(uint(y1)-uint(y0))
		wantPixel := "panic"
		if result := mul(x, dx, dy); result >= 0 {
			wantPixel = strconv.Itoa(result)
		}
		profile := fmt.Sprintf("%d %d %d %d %d %d %d", x, y, z, x0, y0, x1, y1)
		fmt.Fprintf(&input, "%d %s\n", strconv.IntSize, profile)
		fmt.Fprintf(&goInput, "%s %d %d %s\n", profile, wantAdd, wantMul, wantPixel)
		rows = append(rows, fmt.Sprintf("%d %d %s", wantAdd, wantMul, wantPixel))
	}
	numbers := []int{math.MinInt, -1, 0, 1, 2, 4, math.MaxInt - 1, math.MaxInt}
	for _, x := range numbers {
		for _, y := range numbers {
			for _, z := range numbers {
				record(x, y, z, 0, 0, y, z)
			}
		}
	}
	record(4, math.MaxInt, 1, math.MinInt, 0, math.MaxInt, 1)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		value := func() int {
			if random.IntN(2) == 0 {
				return random.IntN(256)
			}
			return int(random.Uint64())
		}
		for range 16800 {
			record(value(), value(), value(), value(), value(), value(), value())
		}
	}
	for i, got := range check.LeanRows("godiff-image-buffer-length", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-image-buffer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_IMAGE_BUFFER_LENGTH_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_IMAGE_BUFFER_LENGTH_INPUT")
	const fixture = "difftest/image/buffer-length/testdata/helpers_test.go"
	if err := check.TestInPackage("image", "TestGoLeanBufferLength", fixture); err != nil {
		return err
	}
	fmt.Printf("%d cases per checked size helper matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
