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
	add := func(value uint64, width, prec, verb, flags int) {
		fmt.Fprintf(&input, "%d %d %d %d %d\n", value, width, prec, verb, flags)
		count++
	}
	for flags := range 256 {
		for verb := range 6 {
			for _, dimensions := range [][2]int{{0, 0}, {3, 0}, {4, 1}, {20, 6}, {80, 68}} {
				for _, value := range []uint64{0, 1, 7, 8, 15, 16, 1 << 63, ^uint64(0)} {
					add(value, dimensions[0], dimensions[1], verb, flags)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			value := random.Uint64()
			if random.IntN(2) == 0 {
				value = uint64(int64(random.IntN(8192) - 4096))
			}
			add(value, random.IntN(100), random.IntN(80), random.IntN(6), random.IntN(256))
		}
	}
	output := check.LeanRows("godiff-fmt-integer-format", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-integer-format-*")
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
	if err := os.Setenv("GOLEAN_FMT_INTEGER_FORMAT_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/integer-format/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtIntegerFormat", dir+"export_test.go", dir+"integer_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt integer formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
