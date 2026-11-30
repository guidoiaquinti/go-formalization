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
	Mask, Index, Package, Name, Fold int
	Want                             string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{0, 0, 0, 0, 0, "0|panic|-1:0|-1:0"}, "0|0|-1:0|-1:0"},
		{fixture{127, 7, 3, 0, 0, "7|panic|0:1|0:1"}, "7|7|0:1|0:1"},
		{fixture{127, -1, 0, 4, 1, "7|panic|-1:0|-1:0"}, "7|panic|6:7|6:7"},
		{fixture{4, 0, 2, 1, 0, "1|3|0:3|0:3"}, "1|3|-1:0|-1:0"},
		{fixture{12, 1, 3, 1, 0, "2|4|1:4|1:4"}, "2|4|0:3|0:3"},
		{fixture{5, 1, 3, 1, 1, "2|3|0:1|0:1"}, "2|3|-1:0|-1:0"},
		{fixture{48, 1, 1, 6, 1, "2|6|0:5|0:5"}, "2|6|1:6|1:6"},
		{fixture{48, 1, 3, 3, 0, "2|6|1:6|1:6"}, "2|6|0:5|0:5"},
		{fixture{48, 0, 1, 3, 0, "2|5|-1:0|-1:0"}, "2|5|1:6|1:6"},
		{fixture{2, 0, 4, 1, 0, "1|2|-1:0|-1:0"}, "1|2|0:2|0:2"},
	}
	f, err := os.CreateTemp("", "golean-type-set-methods-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c.fixture))
		fmt.Fprintln(&input, c.Mask, c.Index, c.Package, c.Name, c.Fold)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPE_SET_METHODS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetMethodsIndependent",
		"difftest/go/types/type-set-methods/testdata/methods_test.go",
		"difftest/go/types/type-set-methods/review/testdata/order_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-type-set-methods", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Print("10 independent cases rejected 10 alternatives; native method ordering and empty-package checks passed")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
