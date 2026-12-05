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
	add := func(mode, callback, srcPos, width, line, col, previous, savedLine, savedCol, errorCount, seed, size int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d\n",
			mode, callback, srcPos, width, line, col, previous, savedLine, savedCol, errorCount, seed, size)
		count++
	}
	for mode := range 2 {
		for callback := range 2 {
			for _, savedLine := range []int{-1, 0, 1} {
				for _, col := range []int{0, 1} {
					for _, previous := range []int{0, 7} {
						add(mode, callback, 9, 4, 3, col, previous, savedLine, -2, 0, 255, 4)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			callback, srcPos, width := random.IntN(2), random.IntN(1025), random.IntN(5)
			line, col, previous := random.IntN(11)-2, random.IntN(4), random.IntN(7)
			savedLine, savedCol, count := random.IntN(7)-3, random.IntN(41)-20, int(random.Uint64())
			pattern, size := random.IntN(256), random.IntN(17)
			for mode := range 2 {
				add(mode, callback, srcPos, width, line, col, previous, savedLine, savedCol, count, pattern, size)
			}
		}
	}
	output := check.LeanRows("godiff-scanner-diagnostics", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-diagnostics-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_DIAGNOSTICS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/diagnostics/testdata/diagnostics_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerDiagnostics", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner diagnostics on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
