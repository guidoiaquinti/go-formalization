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
	add := func(seed, mode int, block [64]int32) {
		fmt.Fprintf(&input, "%d %d", seed, mode)
		for _, x := range block {
			fmt.Fprintf(&input, " %d", x)
		}
		input.WriteByte('\n')
		count++
	}
	for mode := range 3 {
		for _, value := range []int32{0, 1, 127, 128, 129, 254, 255} {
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
			var block, rowBlock [64]int32
			for i := range block {
				block[i] = int32(byte(random.Uint32()))
				rowBlock[i] = int32(random.Uint32())
			}
			add(int(seed), 0, block)
			add(int(seed), 1, rowBlock)
			add(int(seed), 2, block)
		}
	}

	output := check.LeanRows("godiff-jpeg-forward-dct", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-forward-dct-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s %s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_FORWARD_DCT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/forward-dct/testdata/forward_dct_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGForwardDCT", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG forward DCT on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
