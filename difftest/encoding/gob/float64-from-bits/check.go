package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nativeRows() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-gob-float64-from-bits-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_GOB_FLOAT64_FROM_BITS_ROWS", path); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_GOB_FLOAT64_FROM_BITS_ROWS")
	const fixture = "difftest/encoding/gob/float64-from-bits/testdata/float64_from_bits_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanFloat64FromBits", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	data, err := nativeRows()
	if err != nil {
		log.Fatal(err)
	}
	const count = 16 + 2*64 + 3*17000
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		log.Fatalf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	want := make([]string, count)
	for i, row := range rows {
		word, output, ok := strings.Cut(row, " ")
		if !ok {
			log.Fatalf("invalid Go row %q", row)
		}
		fmt.Fprintln(&input, word)
		want[i] = output
	}
	for i, got := range check.LeanRows("godiff-gob-float64-from-bits", count, strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Go row %q, Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("%d exact gob float64FromBits words agreed\n", count)
}
