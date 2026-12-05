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
	add := func(seed, mask, slice int, indices []int) {
		fmt.Fprintf(&input, "%d %d %d", seed, mask, slice)
		for _, i := range indices {
			fmt.Fprintf(&input, " %d", i)
		}
		input.WriteByte(10)
		count++
	}
	for mask := range 8 {
		for slice := range 3 {
			for _, indices := range [][]int{nil, {0}, {1}, {2}, {2, 0}, {1, 1}, {2, 0, 2, 1}} {
				add(17, mask, slice, indices)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			indices := make([]int, random.IntN(10))
			for j := range indices {
				indices[j] = random.IntN(3)
			}
			add(random.IntN(65536), random.IntN(8), random.IntN(3), indices)
		}
	}
	output := check.LeanRows("godiff-fmt-error-wrap", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-error-wrap-*")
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
	if err := os.Setenv("GOLEAN_FMT_ERROR_WRAP_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/fmt/error-wrap/testdata/error_wrap_test.go"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtErrorWrap", "difftest/fmt/error-wrap/testdata/export_test.go", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt error wrappers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
