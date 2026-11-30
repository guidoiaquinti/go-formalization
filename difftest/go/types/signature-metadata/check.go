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
	rows := []fixture{{}}
	for mask := range 64 {
		rows = append(rows, fixture{Live: true, Mask: mask})
	}
	var input bytes.Buffer
	for _, r := range rows {
		present := 0
		if r.Live {
			present = 1
		}
		fmt.Fprint(&input, present)
		for i := range 6 {
			fmt.Fprint(&input, " ", (r.Mask>>i)&1)
		}
		fmt.Fprintln(&input)
	}
	f, err := os.CreateTemp("", "golean-signature-metadata-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, got := range check.LeanRows("godiff-go-types-signature-metadata", len(rows), &input) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SIGNATURE_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanSignatureMetadata", "difftest/go/types/signature-metadata/testdata/signature_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
