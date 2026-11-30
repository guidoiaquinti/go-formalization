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
	Offset                                     int64
	Symbol, Tag, Index, Count, NewCount, Field int
	Want                                       string
}

func main() {
	rows := []fixture{
		{0, 0, 0, 0, 1, 0, 0, "0,0,5|0,0,0|0,0,0|0,0,0,1|0,0,0|0,0,0,0,-1"},
		{7, 1, 3, 2, 3, 1, 1, "1,7,5|1,15,3|1,23,3|1,7,3,3|1,23,3|1,7,3,1,-16"},
		{5, 2, 4, 1, 2, 4, 2, "2,5,5|2,21,1|2,29,4|2,5,4,2|2,29,4|2,5,4,4,48"},
		{3, 2, 2, 1, 2, 2, 0, "2,3,5|2,3,0|2,7,2|2,3,2,2|2,7,2|2,3,2,2,0"},
	}
	f, err := os.CreateTemp("", "golean-rttype-cursor-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Symbol, c.Offset, c.Tag, c.Index, c.Count, c.NewCount, c.Field)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-runtime-cursor", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{2, 0, "1,5,5"},
		{1, 1, "1,15,5"},
		{1, 2, "1,9,3"},
		{1, 3, "1,7,3,2"},
		{2, 4, "2,9,4"},
		{1, 5, "1,7,3,1,16"},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_CURSOR", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/rttype", "TestGoLeanRuntimeCursor", "difftest/cmd/compile/runtime-cursor/testdata/cursor_test.go"))
	fmt.Printf("runtime type cursor review: %d pinned Go/Lean fixtures and %d mutants rejected\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
