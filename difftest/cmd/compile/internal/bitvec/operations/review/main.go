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
	Size, Index int32
	A, B        []uint32
	Want        string
}

func main() {
	rows := []fixture{
		{0, 0, nil, nil, "true|-|-|-|true|0|#*|"},
		{33, 32, []uint32{0, 1}, []uint32{0, 0}, "false|true|0,1|0,0|false|1|#*" + strings.Repeat("0", 32) + "1|0,0"},
		{35, 32, []uint32{8, 5}, []uint32{8, 5}, "true|true|8,5|8,4|false|3|#*0001" + strings.Repeat("0", 28) + "101|0,0"},
		{35, 31, []uint32{0x80000001, 7}, []uint32{0x80000001, 7}, "true|true|2147483649,7|1,7|false|5|#*1" + strings.Repeat("0", 30) + "1111|0,0"},
		{4, 1, []uint32{5}, []uint32{5}, "true|false|7|5|false|2|#*1010|0"},
		{1, 0, []uint32{0}, []uint32{0}, "true|false|1|0|true|0|#*0|0"},
		{33, 31, []uint32{0, 1}, []uint32{0, 1}, "true|false|2147483648,1|0,1|false|1|#*" + strings.Repeat("0", 32) + "1|0,0"},
		{33, 32, []uint32{0, 0}, []uint32{0, 0}, "true|false|0,1|0,0|true|0|#*" + strings.Repeat("0", 33) + "|0,0"},
	}
	f, err := os.CreateTemp("", "golean-compiler-vector-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Size, " ", c.Index)
		for _, words := range [][]uint32{c.A, c.B} {
			for _, w := range words {
				fmt.Fprint(&input, " ", w)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compile-bitvec-operations", len(rows), &input)
	for i, s := range got {
		if s != rows[i].Want {
			log.Fatalf("row %d: got %q, expected %q", i, s, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{1, 0, "true"},   // compare just the first word
		{1, 1, "false"},  // read just the first word
		{4, 2, "5"},      // leave an unset bit unchanged
		{2, 3, "8,0"},    // clear the entire indexed word
		{1, 4, "true"},   // check just the first word
		{3, 5, "2"},      // count only the first word
		{4, 6, "#*0101"}, // display most significant first
		{2, 7, "0,5"},    // clear just the first word
	}
	for i, m := range mutants {
		if gotField := strings.Split(got[m.row], "|")[m.field]; gotField == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_BITVEC_ROWS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanBitVecOperations", "difftest/cmd/compile/internal/bitvec/operations/testdata/ops_test.go"))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanBitVecMutationView", "difftest/cmd/compile/internal/bitvec/operations/review/testdata/view_test.go"))
	fmt.Printf("compiler bit-vector review: %d pinned Go/Lean cases and %d rejected mutations\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
