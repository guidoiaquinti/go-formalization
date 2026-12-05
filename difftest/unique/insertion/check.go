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
	add := func(x, y, z int64, a, b, c uint64, dead int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", x, y, z, a, b, c, dead)
		count++
	}
	for nibble := range 16 {
		for dead := range 2 {
			for _, z := range []int64{0, 1, 2} {
				c := uint64(0xfedcba9876543210)
				b := c ^ (uint64(1) << (4 * nibble))
				hashes := []uint64{c, b, c}
				add(0, 1, z, c, b, hashes[z], dead)
				add(0, 1, z, c, c, c, dead)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			a := random.Uint64()
			b, c := a, a
			if random.IntN(2) == 0 {
				b ^= uint64(1) << random.IntN(64)
			}
			if random.IntN(2) == 0 {
				c ^= uint64(1) << random.IntN(64)
			}
			hash := [3]uint64{a, b, c}
			z := random.IntN(3)
			add(0, 1, int64(z), a, b, hash[z], random.IntN(2))
		}
	}
	output := check.LeanRows("godiff-unique-insertion", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-unique-insertion-*")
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
	if err := os.Setenv("GOLEAN_UNIQUE_INSERTION_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unique/insertion/testdata/insertion_test.go"
	if err := check.TestInPackage("unique", "TestGoLeanUniqueInsertion", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched unique insertion and expansion on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
