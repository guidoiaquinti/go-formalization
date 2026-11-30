package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N            int64
	Split, Flags int
	Raw          []byte
	Want         string
}

func main() {
	cases := []fixture{
		{math.MinInt64, 1, 16, []byte{0xc3, 0xa9, 0, 0xff}, "bool:true|string:195,169,0,255|int64:-9223372036854775808|int:1|rat:2|float:3|nil|nil|nil"},
		{7, 0, 14, nil, "bool:false|string:|int64:7|int:nil|rat:nil|float:nil|nil|nil|nil"},
		{math.MaxInt64, 2, 17, []byte{9, 0}, "bool:true|panic|int64:9223372036854775807|int:1|rat:2|float:3|nil|nil|nil"},
		{-11, 1, 8, []byte{255}, "bool:false|string:255|int64:-11|int:1|rat:2|float:nil|nil|nil|nil"},
	}
	file, err := os.CreateTemp("", "constant-val-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.N, " ", c.Split, " ", c.Flags)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_VAL", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantVal", "difftest/go/constant/val/testdata/val_test.go"))
	must(check.TestInPackage("go/constant", "TestGoLeanValIdentityControl", "difftest/go/constant/val/review/testdata/identity_test.go"))
	rows := check.LeanRows("godiff-go-constant-val", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "bool:false"}, {0, 1, "unflattened"}, {0, 1, "string:195,169,0,239,191,189"},
		{0, 2, "int64:0"}, {1, 3, "nil"}, {1, 4, "nil"}, {1, 5, "nil"}, {2, 1, "nil"},
		{0, 6, "complex"}, {0, 7, "unknown"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Four pinned Go and Lean fixtures reject ten incorrect observations. Native writes verify big-number pointer identity.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
