package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"reflect"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind                 uint
	AllowInvalid, Quoted bool
	Want                 string
}

func main() {
	rows := []struct {
		fixture
		alternative string
	}{
		{fixture{uint(reflect.Invalid), false, true, "0|34"}, "1|34"},
		{fixture{uint(reflect.Bool), true, false, "1|48"}, "0|48"},
		{fixture{uint(reflect.Int64), true, true, "1|34"}, "0|34"},
		{fixture{uint(reflect.Uintptr), false, false, "1|48"}, "0|48"},
		{fixture{uint(reflect.Float32), false, true, "0|34"}, "1|34"},
		{fixture{uint(reflect.String), false, false, "1|48"}, "0|48"},
		{fixture{uint(reflect.String), true, true, "0|34"}, "1|34"},
		{fixture{uint(reflect.Struct), false, true, "0|34"}, "0|48"},
		{fixture{uint(reflect.String) + 256, false, false, "0|48"}, "1|48"},
		{fixture{^uint(0), true, false, "0|48"}, "0|34"},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-kinds-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&wire, r.Kind, bit(r.AllowInvalid), bit(r.Quoted))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_KINDS_REVIEW", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanKindsIndependent", "difftest/encoding/json/v2/kinds/review/testdata/kinds_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-kinds", len(rows), &wire) {
		if got != rows[i].Want || got == rows[i].alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].alternative)
		}
	}
	log.Print("10 native and Lean literal rows rejected 10 alternatives")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
