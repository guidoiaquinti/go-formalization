package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Kind, Variant int
	Legacy        bool
	What, Want    string
}

func unsupported(what string) string {
	cells := make([]string, len(what))
	for i, b := range []byte(what) {
		cells[i] = strconv.Itoa(int(b))
	}
	return "0|0|0|0|" + strings.Join(cells, ",")
}

func main() {
	const plain = "0|0|0|0|="
	rows := []struct {
		row
		reject string
	}{
		{row{Kind: 4, Legacy: true, Want: "1|0|0|0|="}, plain},
		{row{Kind: 7, Legacy: true, Want: plain}, "1|0|0|0|="},
		{row{Kind: 13, Legacy: true, Want: "1|0|0|0|nil pointer"}, "0|0|0|0|="},
		{row{Kind: 5, Legacy: true, Want: "0|1|1|0|="}, "0|1|0|0|="},
		{row{Kind: 8, Legacy: true, Want: plain}, "0|1|1|0|="},
		{row{Kind: 14, Legacy: true, Want: "0|1|1|0|nil pointer"}, plain},
		{row{Kind: 6, Legacy: true, Want: "0|0|1|0|="}, plain},
		{row{Kind: 9, Legacy: true, Want: plain}, "0|0|1|0|="},
		{row{Want: "0|0|1|0|="}, plain},
		{row{Kind: 1, Legacy: true, Want: "0|0|0|1|="}, plain},
		{row{Kind: 3, Legacy: true, Want: plain}, "0|0|0|1|="},
		{row{Kind: 11, Legacy: true, What: "\xff\x00", Want: unsupported("\xff\x00 may not return errors.ErrUnsupported")}, plain},
		{row{Kind: 11, Variant: 1, Legacy: true, What: "Join", Want: unsupported("Join may not return errors.ErrUnsupported")}, plain},
		{row{Kind: 11, Variant: 2, Legacy: true, What: "Is", Want: unsupported("Is may not return errors.ErrUnsupported")}, plain},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-errors-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		legacy := 0
		if r.Legacy {
			legacy = 1
		}
		fmt.Fprint(&wire, r.Kind, " ", legacy)
		for _, b := range []byte(r.What) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_ERRORS", f.Name()))
	must(os.Setenv("GOLEAN_JSONV2_ERRORS_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanErrorClasses", "difftest/encoding/json/v2/error-classes/testdata/error_classes_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-error-classes", len(rows), &wire) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal error-class controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
