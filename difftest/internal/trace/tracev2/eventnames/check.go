package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	temp, err := os.MkdirTemp("", "golean-tracev2-eventnames-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_TRACEV2_EVENT_NAMES_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TRACEV2_EVENT_NAMES_ROWS")
	const fixture = "difftest/internal/trace/tracev2/eventnames/testdata/names_test.go"
	if err := check.TestInPackage("internal/trace/tracev2", "TestGoLeanTraceV2EventNames", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 51009
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-tracev2-eventnames", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 51,009 trace event-name maps")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
