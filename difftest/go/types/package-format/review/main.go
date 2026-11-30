package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Mask, Query, Mode int
	Want                  string
}

func main() {
	const cycle = "0,1,2:dup=lib/one,dup=lib/two,root=demo/root"
	const samePath = "0,1,4:dup=lib/one,root=demo/root"
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Mask: 81, Want: cycle}, "0,1:dup=lib/one,root=demo/root"},
		{fixture{Mask: 3, Want: samePath}, "0,1:dup=lib/one,root=demo/root"},
		{fixture{Mask: 0, Query: 1, Mode: 1, Want: "1,4:dup=lib/one"}, "1:dup=lib/one"},
		{fixture{Op: 1, Mask: 81, Want: "|-"}, "|" + cycle},
		{fixture{Op: 1, Mask: 81, Query: 1, Want: "\"lib/one\"|" + cycle}, "dup|" + cycle},
		{fixture{Op: 1, Mask: 3, Query: 1, Mode: 1, Want: "dup|" + samePath}, "\"lib/one\"|" + samePath},
		{fixture{Op: 2, Query: 6, Mode: 1, Want: "|0"}, "custom.|1"},
		{fixture{Op: 2, Query: 1, Mode: 2, Want: "|1"}, ".|1"},
		{fixture{Op: 2, Query: 1, Want: "lib/one.|0"}, "dup.|0"},
		{fixture{Op: 3, Mask: 17, Query: 1, Mode: 1, Want: "type *\"lib/one\".N is pointer to interface, not interface"}, "type *dup.N is pointer to interface, not interface"},
		{fixture{Op: 3, Query: 3, Want: "type *A is pointer to type parameter, not type parameter"}, "type *A is pointer to interface, not interface"},
		{fixture{Op: 3, Query: 7, Mode: 1, Want: "type dup.P is pointer to interface, not interface"}, "type *dup.P is pointer to interface, not interface"},
		{fixture{Op: 3, Query: 6, Want: "panic"}, "type *<nil> is pointer to interface, not interface"},
	}
	f, err := os.CreateTemp("", "golean-package-format-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Op, r.Mask, r.Query, r.Mode)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_PACKAGE_FORMAT", f.Name()))
	must(os.Setenv("GOLEAN_PACKAGE_FORMAT_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanPackageFormat", "difftest/go/types/package-format/testdata/format_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-package-format", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal package format controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
