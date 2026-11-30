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
	Op, Class, Verb, Plus int
	Want                  string
}

func main() {
	rows := []fixture{
		row(6, 1, 'v', 0, "ADD", "+", "+", "false", "-", "PEXTERN"),
		row(6, 2, 'v', 1, "ADD", "+", "ADD", "false", "-", "PAUTO"),
		row(6, 3, 'β', 1, "ADD", "+", "%!β(Op=6)", "false", "-", "PAUTOHEAP"),
		row(255, 255, 'v', 0, "Op(255)", "Op(255)", "Op(255)", "false", "-", "Class(255)"),
		row(57, 7, 'v', 0, "EQ", "==", "==", "true", "-", "PFUNC"),
		row(63, 8, 'v', 0, "DEREF", "*", "*", "false", "-", "Class(8)"),
		row(92, 0, 'v', 1, "SLICE", "SLICE", "SLICE", "false", "false", "Pxxx"),
		row(93, 0, 'v', 1, "SLICEARR", "SLICEARR", "SLICEARR", "false", "false", "Pxxx"),
		row(94, 0, 'v', 1, "SLICESTR", "SLICESTR", "SLICESTR", "false", "false", "Pxxx"),
		row(95, 0, 'v', 1, "SLICE3", "SLICE3", "SLICE3", "false", "true", "Pxxx"),
		row(96, 0, 'v', 1, "SLICE3ARR", "SLICE3ARR", "SLICE3ARR", "false", "true", "Pxxx"),
	}
	f, err := os.CreateTemp("", "golean-ir-enum-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Op, c.Class, c.Verb, c.Plus)
	}
	must(f.Close())
	got := check.LeanRows("godiff-compiler-ir-enums", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{3, 0, "UNKNOWN"},
		{0, 1, "ADD"},
		{1, 2, wire("+")},
		{2, 2, wire("%!β(Op=ADD)")},
		{4, 3, "false"},
		{10, 4, "false"},
		{3, 5, "Pxxx"},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], ":")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_COMPILER_IR_ENUMS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIREnums", "difftest/cmd/compile/ir-enums/testdata/enums_test.go"))
	fmt.Printf("compiler enum review: %d pinned Go/Lean fixtures and %d mutants rejected\n", len(rows), len(mutants))
}

func row(op, class int, verb rune, plus int, name, syntax, formatted, cmp, slice, className string) fixture {
	return fixture{op, class, int(verb), plus, strings.Join([]string{name, syntax, wire(formatted), cmp, slice, className}, ":")}
}
func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
