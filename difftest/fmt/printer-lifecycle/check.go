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
	add := func(flags, length, capacity, errors, errorCapacity int) {
		if flags&32 != 0 {
			length, capacity = 0, 0
		}
		if flags&64 != 0 {
			errors, errorCapacity = 0, 0
		}
		fmt.Fprintf(&input, "%d %d %d %d %d\n", flags, length, capacity, errors, errorCapacity)
		count++
	}
	for flags := range 128 {
		for _, capacity := range []int{0, 1, 65535, 65536, 65537} {
			for _, errorCapacity := range []int{0, 1, 7, 8, 9} {
				add(flags, min(5, capacity), capacity, min(3, errorCapacity), errorCapacity)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity, errorCapacity := random.IntN(65538), random.IntN(10)
			add(random.IntN(128), random.IntN(capacity+1), capacity, random.IntN(errorCapacity+1), errorCapacity)
		}
	}
	output := check.LeanRows("godiff-fmt-printer-lifecycle", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-printer-lifecycle-*")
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
	if err := os.Setenv("GOLEAN_FMT_PRINTER_LIFECYCLE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/printer-lifecycle/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPrinterLifecycle", dir+"export_test.go", dir+"lifecycle_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt printer lifecycle on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
