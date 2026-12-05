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
	add := func(flags int, transform, r, g, b byte) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", flags&1, flags>>1, transform, r, g, b)
		count++
	}
	for flags := range 4 {
		for transform := range 256 {
			for _, r := range []byte{0, 'R'} {
				for _, g := range []byte{0, 'G'} {
					for _, b := range []byte{0, 'B'} {
						add(flags, byte(transform), r, g, b)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(4), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()), byte(random.Uint32()))
		}
	}

	output := check.LeanRows("godiff-jpeg-is-rgb", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-is-rgb-*")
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
	if err := os.Setenv("GOLEAN_JPEG_IS_RGB_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/is-rgb/testdata/is_rgb_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGIsRGB", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG RGB classification on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
