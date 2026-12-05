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
	add := func(value uint64, width, flags int) {
		row := fmt.Sprintf("%d %d %d", value, width, flags)
		fmt.Fprintln(&input, row)
		inputs = append(inputs, row)
		count++
	}
	for flags := range 16 {
		for _, width := range []int{0, 1, 2, 4, 17} {
			for _, value := range []uint64{0, 7, 9, 10, 13, 27, 39, 92, 0xa0, 0xe9, 0x2028, 0x1f600, 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xd800,
				0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000,
				0x100000041, 0xffffffffffffffff} {
				add(value, width, flags)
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
			add(value, random.IntN(32), random.IntN(16))
		}
	}
	output := check.LeanRows("godiff-fmt-character", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-character-*")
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
	if err := os.Setenv("GOLEAN_FMT_CHARACTER_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/character/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtCharacter", dir+"export_test.go", dir+"character_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt character formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
