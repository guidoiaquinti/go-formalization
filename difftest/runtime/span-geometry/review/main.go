package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	type witness struct {
		Input       [6]uint64
		Want        string
		Alternative string
	}
	cases := []witness{
		{[6]uint64{8192, 24, 178956971, 8223, 0, 0}, "8192 342 1 8216 0 0 false", "8192 342 342 16400 0 0 false"},
		{[6]uint64{9, 1 << 63, 4294967295, 8, 255, 0}, "9 7 4294967295 9223372036854775817 254 127 true", "9 7 0 9 255 255 false"},
		{[6]uint64{18446744073709551612, 7, 1 << 31, 1, 128, 1}, "18446744073709551612 0 2 10 1 64 false", "18446744073709551612 0 2 18446744073709551615 1 64 true"},
		{[6]uint64{40, 0, 4294967295, 2147483690, 42, 1}, "40 2147483689 2147483649 40 85 21 false", "40 0 0 40 84 21 false"},
		{[6]uint64{5, 11, 0, 18446744073709551615, 254, 0}, "5 0 0 5 252 127 false", "5 0 0 5 252 127 true"},
		{[6]uint64{0, 8, 1 << 29, 1 << 63, 1, 0}, "0 0 0 0 2 0 true", "0 1152921504606846976 1152921504606846976 9223372036854775808 2 0 false"},
	}
	f, err := os.CreateTemp("", "golean-span-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, c := range cases {
		must(enc.Encode(c))
		x := c.Input
		fmt.Fprintln(&wire, x[0], x[1], x[2], x[3], x[4], x[5])
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SPAN_REVIEW", f.Name()))
	const dir = "difftest/runtime/span-geometry/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanGeometryIndependent",
		dir+"testdata/export_test.go", dir+"review/testdata/geometry_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-span-geometry", len(cases), &wire) {
		c := cases[i]
		if got != c.Want || got == c.Alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, c.Want, c.Alternative)
		}
	}
	log.Printf("checked %d independent rows and rejected %d alternate receipts", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
