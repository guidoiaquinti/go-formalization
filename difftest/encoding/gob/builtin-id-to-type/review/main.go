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
	temp, err := os.MkdirTemp("", "golean-gob-builtin-id-to-type-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_GOB_REVIEW_BUILTIN_ID_ROWS", path); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_GOB_REVIEW_BUILTIN_ID_ROWS")
	const fixture = "difftest/encoding/gob/builtin-id-to-type/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewBuiltinIdToType", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	data, err := nativeRows()
	if err != nil {
		log.Fatal(err)
	}
	const count = 12
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count+1 {
		log.Fatalf("got %d Go rows, want %d", len(rows), count+1)
	}
	var input strings.Builder
	fmt.Fprintln(&input, rows[0])
	rows = rows[1:]
	want := make([]string, count)
	for i, row := range rows {
		word, output, ok := strings.Cut(row, "|")
		if !ok {
			log.Fatalf("invalid Go row %q", row)
		}
		fmt.Fprintln(&input, word)
		want[i] = output
	}
	for i, got := range check.LeanRows("godiff-gob-builtin-id-to-type", count, strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("Go row %q, Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("%d independent gob builtinIdToType controls agreed\n", count)
}
