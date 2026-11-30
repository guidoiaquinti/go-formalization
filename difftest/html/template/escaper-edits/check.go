package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// The slot model has three cases. The stored value is passed through unchanged.
	values := []int64{0, 1, -1}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			values = append(values, int64(rng.Uint64()))
		}
	}
	var wire bytes.Buffer
	for i, v := range values {
		fmt.Fprintln(&wire, i%3, v)
	}
	for i, got := range check.LeanRows("godiff-html-template-escaper-edits", len(values), &wire) {
		want := []string{strconv.FormatInt(values[i], 10), "shared", "nil-map"}[i%3]
		if got != strings.Join([]string{want, want, want}, " ") {
			log.Fatalf("row %d: Lean %q, expected %q per editor", i, got, want)
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscaperEdits", "difftest/html/template/escaper-edits/testdata/edits_test.go"); err != nil {
		log.Fatal(err)
	}
}
