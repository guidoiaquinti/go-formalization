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
	temp, err := os.MkdirTemp("", "golean-gob-encoder-type-string-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_GOB_GOB_ENCODER_TYPE_STRING", path); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_GOB_GOB_ENCODER_TYPE_STRING")
	const fixture = "difftest/encoding/gob/gob-encoder-type-string/testdata/gob_encoder_type_string_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanGobEncoderTypeString", fixture); err != nil {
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
	if len(rows) != 536 {
		log.Fatalf("got %d Go profiles, want 536", len(rows))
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
	for i, got := range check.LeanRows("godiff-gob-gob-encoder-type-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("profile %q: Lean got %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Println("536 exact gob encoder descriptor string profiles agreed")
}
