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
	N, I, M int32
	A, B, C []uint32
	Want    string
}

func main() {
	cases := []fixture{
		{33, 3, 32, []uint32{5, 1}, []uint32{6, 0}, []uint32{9}, "9,1|7,1|4,0|1,1|4294967290,0|32"},
		{65, 31, 100, []uint32{0, 0, 1}, []uint32{0, 8, 1}, []uint32{0, 9, 0, 4}, "0,9,0|0,8,1|0,0,1|0,0,0|4294967295,4294967295,0|64"},
		{1, 1, 32, []uint32{0}, []uint32{1}, []uint32{1 << 31}, "2147483648|1|0|0|1|-1"},
		{0, 0, 0, nil, nil, nil, "|||||-1"},
		{32, 31, 0, []uint32{1 << 31}, []uint32{0}, nil, "2147483648|2147483648|0|2147483648|2147483647|31"},
	}
	file, err := os.CreateTemp("", "compiler-bitvec-logical-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.N, " ", c.I, " ", c.M)
		for _, words := range [][]uint32{c.A, c.B, c.C} {
			for _, word := range words {
				fmt.Fprint(&input, " ", word)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_VECTOR_LOGICAL", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/bitvec", "TestGoLeanVectorLogical", "difftest/cmd/compile/internal/bitvec/logical/testdata/logical_test.go"))
	rows := check.LeanRows("godiff-compile-bitvec-logical", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "9,0"}, {1, 0, "0,9,0,4"}, {2, 0, "0"}, {0, 1, "3,1"}, {0, 2, "7,1"}, {0, 3, "2,0"},
		{0, 4, "4294967290,4294967294"}, {0, 5, "2"}, {1, 5, "-1"}, {2, 5, "0"}, {4, 5, "-1"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d col %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Five pinned Go and Lean fixtures reject eleven incorrect observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
