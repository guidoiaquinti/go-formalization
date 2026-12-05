package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-pkg-path/"
	if err := check.TestInPackage("reflect", "TestGoLeanRtypePkgPathReview",
		dir+"testdata/bridge_test.go", dir+"review/testdata/pkg_path_review_test.go"); err != nil {
		log.Fatal(err)
	}
	witnesses := []struct {
		prefix, path, want string
	}{
		{"1 1", "encoding/json", "|encoding/json"},
		{"1 1", "math/rand/v2", "|math/rand/v2"},
		{"1 1", "", "|"},
		{"1 0", "ignored", "|"},
		{"0 1", "foreign/pkg", "|"},
		{"0 0", "", "|"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		input.WriteString(w.prefix)
		for _, point := range w.path {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
	}
	for i, got := range check.LeanRows("godiff-reflect-type-pkg-path", len(witnesses), strings.NewReader(input.String())) {
		if want := witnesses[i].want; got != want {
			log.Fatalf("Lean package-path row %d = %q, want %q", i+1, got, want)
		}
	}
	fmt.Printf("Go and Lean passed package-path controls, including %d Lean metadata rows.\n", len(witnesses))
}
