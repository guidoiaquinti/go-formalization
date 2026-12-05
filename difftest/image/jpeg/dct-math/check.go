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
	add := func(x0, x1, cosine, sine int32, x uint64, bits int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", x0, x1, cosine, sine, x, bits)
		count++
	}
	for _, bits := range []int{-64, -5, -4, -3, 0, 1, 26, 31, 58, 59, 60, 61, 64} {
		for _, x := range []uint64{0, 1, 1 << 60, 1<<63 - 1, 1 << 63, ^uint64(0)} {
			add(0, 0, -1<<31, 1<<31-1, x, bits)
			add(-1<<31, 1<<31-1, -1<<31, 1<<31-1, x, bits)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(int32(random.Uint32()), int32(random.Uint32()), int32(random.Uint32()),
				int32(random.Uint32()), random.Uint64(), random.IntN(129)-64)
		}
	}

	output := check.LeanRows("godiff-jpeg-dct-math", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-jpeg-dct-math-*")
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
	if err := os.Setenv("GOLEAN_JPEG_DCT_MATH_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/dct-math/testdata/dct_math_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGDCTMath", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG DCT arithmetic on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
