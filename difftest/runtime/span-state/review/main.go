package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Old, Value uint8
	Null       bool
	Want       string
}

func main() {
	cases := []struct {
		fixture
		alt string
	}{
		{fixture{0, 255, false, "0 255 255"}, "0 0 0"},
		{fixture{255, 0, false, "255 0 0"}, "0 0 0"},
		{fixture{127, 128, false, "127 128 128"}, "127 0 0"},
		{fixture{128, 127, false, "128 127 127"}, "128 128 128"},
		{fixture{34, 34, false, "34 34 34"}, "1 1 1"},
		{fixture{2, 1, false, "2 1 1"}, "1 2 2"},
		{fixture{0, 0, true, "panic panic"}, "0 0 0"},
	}
	f, err := os.CreateTemp("", "go-lean-span-state-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire strings.Builder
	for _, c := range cases {
		nilFlag := 0
		if c.Null {
			nilFlag = 1
		}
		fmt.Fprintln(&wire, c.Old, c.Value, nilFlag)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-span-state", len(cases), strings.NewReader(wire.String())) {
		if got != cases[i].Want || got == cases[i].alt {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].alt)
		}
	}
	must(os.Setenv("GOLEAN_SPAN_STATE_REVIEW", f.Name()))
	const dir = "difftest/runtime/span-state/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanStateReview", dir+"export_test.go", dir+"state_review_test.go"))
	fmt.Printf("passed %d literal receipts, including separate nil get/set panics\n", len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
