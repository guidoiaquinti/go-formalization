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
	total, count := 0, 0
	file, err := os.CreateTemp("", "golean-jpeg-inverse-dct-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	flush := func() error {
		if count == 0 {
			return nil
		}
		output := check.LeanRows("godiff-jpeg-inverse-dct", count, bytes.NewReader(input.Bytes()))
		for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
			if _, err := fmt.Fprintf(file, "%s %s\n", row, output[i]); err != nil {
				return err
			}
		}
		total += count
		count = 0
		input.Reset()
		return nil
	}
	add := func(seed, mode int, block [64]int32) {
		fmt.Fprintf(&input, "%d %d", seed, mode)
		for _, x := range block {
			fmt.Fprintf(&input, " %d", x)
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 3 {
		for _, value := range []int32{-1 << 31, -32768, -1, 0, 1, 32767, 1<<31 - 1} {
			var block [64]int32
			for i := range block {
				block[i] = value
			}
			add(0, mode, block)
		}
		for point := range 64 {
			var block [64]int32
			block[point] = 255
			add(0, mode, block)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var block, wideBlock [64]int32
			for i := range block {
				block[i] = int32(int16(random.Uint32()))
				wideBlock[i] = int32(random.Uint32())
			}
			add(int(seed), 0, wideBlock)
			add(int(seed), 1, wideBlock)
			add(int(seed), 2, block)
			if count >= 4096 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_INVERSE_DCT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/inverse-dct/testdata/inverse_dct_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGInverseDCT", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG inverse DCT on %d cases\n", total)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
