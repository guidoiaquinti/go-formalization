package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Live bool
	Mask int
	Want string
}

func main() {
	rows := []struct {
		fixture
		alternative string
	}{
		{fixture{false, 63, "panic|panic|panic|panic|panic|panic|signature:nil"}, "nil|nil|nil|nil|nil|false|nil"},
		{fixture{true, 0, "nil|nil|nil|nil|nil|false|signature:7"}, "panic|panic|panic|panic|panic|panic|signature:nil"},
		{fixture{true, 1, "1|nil|nil|nil|nil|false|signature:7"}, "nil|nil|nil|nil|nil|false|signature:7"},
		{fixture{true, 2, "nil|2|nil|nil|nil|false|signature:7"}, "nil|nil|2|nil|nil|false|signature:7"},
		{fixture{true, 4, "nil|nil|3|nil|nil|false|signature:7"}, "nil|3|nil|nil|nil|false|signature:7"},
		{fixture{true, 8, "nil|nil|nil|4|nil|false|signature:7"}, "nil|nil|nil|nil|4|false|signature:7"},
		{fixture{true, 16, "nil|nil|nil|nil|5|false|signature:7"}, "nil|nil|nil|5|nil|false|signature:7"},
		{fixture{true, 32, "nil|nil|nil|nil|nil|true|signature:7"}, "nil|nil|nil|nil|nil|false|signature:7"},
		{fixture{true, 63, "1|2|3|4|5|true|signature:7"}, "1|2|2|4|4|true|signature:nil"},
	}
	f, err := os.CreateTemp("", "golean-signature-metadata-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		present := 0
		if row.Live {
			present = 1
		}
		fmt.Fprint(&input, present)
		for i := range 6 {
			fmt.Fprint(&input, " ", (row.Mask>>i)&1)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SIGNATURE_METADATA", f.Name()))
	const base = "difftest/go/types/signature-metadata/"
	must(check.TestInPackage("go/types", "TestGoLeanSignatureMetadataIndependent", base+"testdata/signature_test.go", base+"review/testdata/identity_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-signature-metadata", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].alternative {
			log.Fatalf("row %d: received %q, expected %q, alternative %q", i, got, rows[i].Want, rows[i].alternative)
		}
	}
	log.Printf("%d literal native and Lean rows rejected %d alternatives", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
