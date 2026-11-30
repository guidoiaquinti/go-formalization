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

type fixture struct {
	IDs  [8]int
	Want string
}

func main() {
	cases := []fixture{
		{[8]int{0, 2, 3, 1, 2, 0, 1, 2}, "0|2|3|1|2:-17:2|0:2|1|2"},
		{[8]int{2, 1, 0, 3, 0, 2, 0, 3}, "2|1|0|3|0:-17:2|2:0|0|3"},
		{[8]int{1, 0, 2, 0, 3, 1, 2, 0}, "1|0|2|0|3:-17:2|1:3|2|0"},
	}
	file, err := os.CreateTemp("", "compiler-ir-symbol-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		for _, id := range c.IDs {
			fmt.Fprint(&input, id, " ")
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_IR_SYMBOLS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIRSymbols", "difftest/cmd/compile/ir-symbols/testdata/symbols_test.go"))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIRSharedSymbolControl", "difftest/cmd/compile/ir-symbols/review/testdata/identity_test.go"))
	rows := check.LeanRows("godiff-compiler-ir-symbols", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	ids := cases[0].IDs
	mutations := []struct {
		row, col int
		wrong    string
	}{
		{0, 0, strconv.Itoa(ids[1])}, {0, 1, strconv.Itoa(ids[0])}, {0, 2, "0"}, {0, 3, strconv.Itoa(ids[4])},
		{0, 4, fmt.Sprintf("%d:-17:2", ids[3])}, {0, 4, fmt.Sprintf("%d:0:0", ids[4])},
		{0, 5, fmt.Sprintf("%d:%d", ids[5], ids[3])}, {0, 6, strconv.Itoa(ids[7])}, {0, 7, strconv.Itoa(ids[6])},
		{1, 5, "2:3"},
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d col %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Three pinned Go and Lean fixtures reject ten incorrect symbol observations. Native control checks live shared updates.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
