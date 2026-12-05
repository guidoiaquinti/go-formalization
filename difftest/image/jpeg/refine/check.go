package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(mode, zig, stop, nz, delta, eob, symbol, seed int, a uint32, n int, data []byte) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d", mode, zig, stop, nz, delta, eob, symbol, seed, a, n)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 2 {
		for _, bounds := range [][2]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {1, 15}, {60, 63}} {
			for _, symbol := range []int{0, 1, 2, 16, 17, 240, 241} {
				for _, eob := range []int{0, 1, 2} {
					for _, bits := range []uint32{0, 65535} {
						add(mode, bounds[0], bounds[1], 0, 1, eob, symbol, 19, bits, 16, []byte{0, 255, 1})
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(10))
			for j := range data {
				data[j] = []byte{0, 255, byte(random.Uint32())}[random.IntN(3)]
			}
			zig, stop := random.IntN(64), random.IntN(64)
			if random.IntN(8) == 0 {
				zig, stop = 0, 0
			}
			nz, delta := random.IntN(18)-1, 1<<random.IntN(14)
			eob := random.IntN(2) * random.IntN(16)
			symbol := []int{0, 1, 2, 16, 17, 32, 225, 240, 241, random.IntN(256)}[random.IntN(10)]
			pattern, a, n := random.IntN(256), random.Uint32(), random.IntN(17)
			for mode := range 2 {
				add(mode, zig, stop, nz, delta, eob, symbol, pattern, a, n, data)
			}
		}
	}
	output := check.LeanRows("godiff-jpeg-refine", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-refine-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_REFINE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/refine/testdata/refine_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGRefine", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG coefficient refinement on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
