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
	add := func(old, replacement, flags int, w, p int64, scratch [68]byte) {
		fmt.Fprintf(&input, "%d %d %d %d %d", old, replacement, flags, w, p)
		for _, b := range scratch {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	var fixed [68]byte
	for index := range fixed {
		fixed[index] = byte(index + 1)
	}
	for flags := range 512 {
		for old := range 3 {
			for replacement := range 3 {
				for _, edge := range []int64{-1 << 31, 0, 1<<31 - 1} {
					add(old, replacement, flags, edge, ^edge, fixed)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var scratch [68]byte
			for i := range scratch {
				scratch[i] = byte(random.Uint32())
			}
			add(random.IntN(3), random.IntN(3), random.IntN(512),
				int64(int(random.Uint64())), int64(int(random.Uint64())), scratch)
		}
	}
	output := check.LeanRows("godiff-fmt-reset", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-reset-*")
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
	if err := os.Setenv("GOLEAN_FMT_RESET_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/fmt/reset/testdata/reset_test.go"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtReset", fixture, "difftest/fmt/reset/testdata/export_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt formatter reset on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
