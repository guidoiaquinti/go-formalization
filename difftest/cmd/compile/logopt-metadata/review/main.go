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
	Format, A, AL, AC, B, BL, BC, Size, I, J int
	Pass                                     []byte
	Want                                     string
}

func main() {
	cases := []fixture{
		{1, 0, 91, 200, 1, 1, 2, 4, 0, 3, []byte{32, 9, 32, 255}, "true|95,9,95,255|4|true|3,1,2,0|91,200,1,2"},
		{0, 0, 9, 255, 0, 9, 451, 2, 1, 0, nil, "false||2|false|1,0|9,255,9,255"},
		{255, 1, 1048578, 100, 0, 1048573, 257, 0, 0, 0, []byte("a  b"), "panic|97,95,95,98|0|-||1048574,0,1048573,255"},
		{1, 0, 14, 2, 0, 14, 1, 2, 0, 1, []byte{194, 160}, "true|194,160|2|false|1,0|14,2,14,1"},
	}
	file, err := os.CreateTemp("", "compiler-logopt-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Format, " ", c.A, " ", c.AL, " ", c.AC, " ", c.B, " ", c.BL, " ", c.BC, " ", c.Size, " ", c.I, " ", c.J)
		for _, b := range c.Pass {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_LOGOPT_ROWS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/logopt", "TestGoLeanLogoptMetadata", "difftest/cmd/compile/logopt-metadata/testdata/metadata_test.go"))
	rows := check.LeanRows("godiff-compiler-logopt-metadata", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{2, 0, "true"}, {0, 1, "95,95,95,255"}, {2, 1, "97,95,98"}, {3, 1, "95"},
		{2, 2, "1"}, {0, 3, "false"}, {1, 3, "true"}, {3, 3, "true"}, {0, 4, "0,1,2,3"},
		{2, 5, "1048574,100,1048573,255"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Four pinned Go and Lean fixtures reject ten incorrect observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
