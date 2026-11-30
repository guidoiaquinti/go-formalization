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
	N, Count, Take int
	Words          []uint32
	Want           string
}

func main() {
	cases := []fixture{
		{0, 0, 3, nil, "0:0:|0:0:0:|0:0:/0:0:/0:0:|"},
		{32, 1, 1, []uint32{9}, "32:1:0|32:1:1:0|32:1:9|"},
		{33, 3, 2, []uint32{1, 2, 3, 4, 5, 6}, "33:2:0,0|33:2:6:0,0,0,0,0,0|33:6:1,2/33:4:3,4|5,6"},
		{64, 0, 0, nil, "64:2:0,0|64:2:0:||"},
	}
	file, err := os.CreateTemp("", "compiler-bitvec-construction-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.N, " ", c.Count, " ", c.Take)
		for _, word := range c.Words {
			fmt.Fprint(&input, " ", word)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_VECTOR_CONSTRUCT", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanVectorConstruct", "difftest/cmd/compile/internal/bitvec/construct/testdata/construct_test.go"))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanConstructBackingControl", "difftest/cmd/compile/internal/bitvec/construct/review/testdata/backing_test.go"))
	rows := check.LeanRows("godiff-compile-bitvec-construct", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{1, 0, "32:2:0,0"}, {2, 0, "33:1:0"}, {2, 1, "33:2:3:0,0,0"}, {3, 1, "64:0:0:"},
		{0, 2, "0:0:"}, {2, 2, "33:2:1,2/33:2:3,4"}, {2, 3, "3,4,5,6"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Four pinned Go and Lean fixtures reject seven incorrect observations. Native writes confirm both returned views share backing.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
