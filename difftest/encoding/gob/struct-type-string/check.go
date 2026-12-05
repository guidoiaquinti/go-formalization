package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nativeCases() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-gob-struct-display-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_GOB_STRUCT_DISPLAY", path); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_GOB_STRUCT_DISPLAY")
	const fixture = "difftest/encoding/gob/struct-type-string/testdata/struct_type_string_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanStructTypeString", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	data, err := nativeCases()
	if err != nil {
		log.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 1324 {
		log.Fatalf("got %d Go profiles, want 1324", len(rows))
	}
	var input strings.Builder
	wants := make([]string, len(rows))
	for i, row := range rows {
		profile, want, ok := strings.Cut(row, "|")
		if !ok {
			log.Fatalf("invalid Go row %q", row)
		}
		fmt.Fprintln(&input, profile)
		wants[i] = want
	}
	for i, got := range check.LeanRows("godiff-gob-struct-type-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("profile %q: Lean got %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Println("1324 exact gob struct descriptor profiles agreed")
}
