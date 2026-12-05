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
	add := func(flags, consumed, limit, width, length, capacity int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", flags, consumed, limit, width, length, capacity)
		count++
	}
	for flags := range 128 {
		for _, capacity := range []int{0, 1, 1023, 1024, 1025} {
			for _, length := range []int{0, capacity} {
				add(flags, 7, 42, 19, length, capacity)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(1050)
			add(random.IntN(128), random.IntN(30), random.IntN(50), random.IntN(50),
				random.IntN(capacity+1), capacity)
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-lifecycle", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-lifecycle-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCANNER_LIFECYCLE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-lifecycle/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerLifecycle", dir+"export_test.go", dir+"lifecycle_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner lifecycle on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
