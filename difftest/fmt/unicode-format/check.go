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
	var inputs []string
	add := func(value uint64, width, prec, flags int) {
		row := fmt.Sprintf("%d %d %d %d", value, width, prec, flags)
		fmt.Fprintln(&input, row)
		inputs = append(inputs, row)
		count++
	}
	for flags := range 32 {
		for _, prec := range []int{0, 3, 4, 5, 16, 59, 60, 67} {
			for _, value := range []uint64{0, 9, 15, 16, 32, 39, 92, 0x7f, 0xa0, 0xe9,
				0xfff, 0x1000, 0xd800, 0xfffd, 0x1f600, 0x10ffff, 0x110000, 0x100000041, ^uint64(0)} {
				for _, width := range []int{0, 7, 85} {
					add(value, width, prec, flags)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			value := random.Uint64()
			if random.IntN(2) == 0 {
				value %= 0x110000
			}
			add(value, random.IntN(100), random.IntN(80), random.IntN(32))
		}
	}
	output := check.LeanRows("godiff-fmt-unicode-format", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-unicode-format-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range inputs {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_UNICODE_FORMAT_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/unicode-format/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtUnicodeFormat", dir+"export_test.go", dir+"unicode_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt Unicode formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
