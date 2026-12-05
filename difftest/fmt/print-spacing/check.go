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
	add := func(values ...int64) {
		fmt.Fprint(&input, 0)
		for _, value := range values {
			fmt.Fprintf(&input, " %d", value)
		}
		input.WriteByte('\n')
		count++
	}
	add()
	for a := int64(0); a < 7; a++ {
		add(a, 0)
		for b := int64(0); b < 7; b++ {
			for c := int64(0); c < 7; c++ {
				add(a, -1, b, 0, c, 37)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var args []int64
			for range random.IntN(10) {
				args = append(args, int64(random.IntN(7)), int64(random.Uint64()))
			}
			add(args...)
		}
	}
	output := check.LeanRows("godiff-fmt-print-spacing", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-print-spacing-*")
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
	if err := os.Setenv("GOLEAN_FMT_PRINT_SPACING_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/print-spacing/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPrintSpacing", dir+"export_test.go", dir+"spacing_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt print spacing on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
