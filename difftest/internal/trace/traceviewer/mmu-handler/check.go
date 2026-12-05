package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	// Exhaust the observable mode classes and include near misses.
	cases := []struct{ mode, route string }{
		{"plot", "plot"}, {"details", "details"}, {"", "page"},
		{"Plot", "page"}, {"DETAILS", "page"}, {"plot ", "page"},
		{"details,plot", "page"}, {"unknown", "page"},
	}
	for _, tc := range cases {
		fmt.Fprintln(&input, tc.mode)
	}
	for i, got := range check.LeanRows("godiff-traceviewer-mmu-handler", len(cases), &input) {
		if got != cases[i].route {
			return fmt.Errorf("mode %q: Lean returned %q, want %q", cases[i].mode, got, cases[i].route)
		}
	}
	const fixture = "difftest/internal/trace/traceviewer/mmu-handler/testdata/mmu_handler_test.go"
	return check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMMUHandler", fixture)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
