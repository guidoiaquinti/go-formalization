package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [9]int
	A, B []byte
	Want string
}

func main() {
	rows := []fixture{
		{[9]int{0, 30, 4, 1, 9, 9, 2, 0, 1}, []byte("\t +\xff"), []byte("\t +\xfe"), "9,32,43|true|false|2|true|1,0"},
		{[9]int{0, 1, 3, 2, 1, 3, 3, 0, 2}, []byte("é"), []byte("ê"), "195|false|false|3|false|2,1,0"},
		{[9]int{0, 7, 2, 0, 7, 9, 2, 1, 0}, []byte("\x00-.5"), []byte("\x00-.55"), "0,45,46,53|true|true|2|false|1,0"},
		{[9]int{1, 2, 0, 1, 2, 0, 0, 0, 0}, []byte("\t "), nil, "|false|true|0|-|"},
		{[9]int{1, 1048574, 7, 1, 1048575, 9, 2, 0, 1}, []byte("\xff5"), []byte("\xff6"), "255|false|true|2|false|1,0"},
	}
	f, err := os.CreateTemp("", "golean-base-diagnostics-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		for _, x := range c.V {
			fmt.Fprint(&input, x, " ")
		}
		fmt.Fprint(&input, len(c.A))
		for _, raw := range [][]byte{c.A, c.B} {
			for _, b := range raw {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-base-diagnostic-utils", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{1, 0, ""},      // compare complete runes instead of bytes
		{0, 1, "false"}, // require more digits after the sign
		{1, 2, "true"},  // compare base filenames instead of identity
		{3, 3, "1"},     // give an empty diagnostic list a sentinel element
		{0, 4, "false"}, // sort by filename instead of registered index
		{1, 5, "0,1,2"}, // leave the original ordering untouched
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_BASE_DIAGNOSTICS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/base", "TestGoLeanBaseDiagnosticUtils", "difftest/cmd/compile/internal/base/diagnostic-utils/testdata/utils_test.go"))
	fmt.Printf("compiler base diagnostic review: %d pinned Go/Lean cases and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
