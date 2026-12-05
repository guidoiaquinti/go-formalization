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
	temp, err := os.MkdirTemp("", "golean-operand-pos-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_OPERAND_POS", path); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_OPERAND_POS")
	const fixture = "difftest/go/types/operand-pos/testdata/operand_pos_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanOperandPos", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	data, err := nativeRows()
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 4354 {
		log.Fatalf("got %d Go profiles, want 4354", len(lines))
	}
	var input strings.Builder
	wants := make([]string, len(lines))
	for i, line := range lines {
		row, want, ok := strings.Cut(line, "|")
		if !ok {
			log.Fatalf("invalid Go profile %q", line)
		}
		fmt.Fprintln(&input, row)
		wants[i] = want
	}
	for i, got := range check.LeanRows("godiff-go-types-operand-pos", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("profile %q: Lean got %q, want %q", lines[i], got, wants[i])
		}
	}
	fmt.Println("4354 exact operand.Pos profiles matched in Go and Lean")
}
