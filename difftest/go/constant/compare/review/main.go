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

type specimen struct {
	Tag         int
	N, D, I, ID int64
	Raw         []byte
}

type fixture struct {
	Op   int
	A, B specimen
	Want bool
}

func main() {
	num := func(tag int, n, d int64) specimen { return specimen{Tag: tag, N: n, D: d, ID: 1} }
	complex := func(n, d, i, id int64) specimen { return specimen{Tag: 6, N: n, D: d, I: i, ID: id} }
	text := func(b ...byte) specimen { return specimen{Tag: 2, Raw: b} }
	cases := []fixture{
		{1, num(0, 0, 1), num(3, 17, 1), false},
		{0, num(1, 1, 1), num(1, 0, 1), false},
		{1, num(1, 1, 1), num(1, 0, 1), true},
		{4, text(0xff), text(0x7f, 0), true},
		{2, text('a', 0), text('a', 0, 0), true},
		{4, num(4, 9007199254740993, 1), num(7, 9007199254740992, 1), true},
		{0, num(5, 3, 4), num(7, 6, 8), true},
		{3, num(5, -3, 4), num(7, -6, 8), true},
		{2, num(5, -3, 4), num(7, -6, 8), false},
		{5, num(3, -3, 1), num(5, -7, 2), true},
		{0, num(5, 3, 4), complex(6, 8, 0, 1), true},
		{1, complex(3, 4, 1, 8), num(7, 6, 8), true},
		{0, complex(3, 4, 1, 8), complex(6, 8, 2, 16), true},
		{0, complex(5, 4, 1, 8), complex(6, 8, 2, 16), false},
	}
	file, err := os.CreateTemp("", "constant-compare-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		a, b := c.A, c.B
		fmt.Fprint(&input, c.Op, " ", a.Tag, " ", a.N, " ", a.D, " ", a.I, " ", a.ID, " ",
			b.Tag, " ", b.N, " ", b.D, " ", b.I, " ", b.ID, " ", len(a.Raw))
		for _, raw := range [][]byte{a.Raw, b.Raw} {
			for _, octet := range raw {
				fmt.Fprint(&input, " ", octet)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_COMPARE", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantCompare", "difftest/go/constant/compare/testdata/compare_test.go"))
	rows := check.LeanRows("godiff-go-constant-compare", len(cases), &input)
	for i, got := range rows {
		if got != strconv.FormatBool(cases[i].Want) {
			log.Fatalf("row %d: got %q, want %t", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong bool
	}{
		{0, true}, // Treat an Unknown-to-known comparison as ordinary inequality.
		{3, int8(cases[3].A.Raw[0]) > int8(cases[3].B.Raw[0])},
		{5, float64(cases[5].A.N) > float64(cases[5].B.N)},
		{6, cases[6].A.N == cases[6].B.N && cases[6].A.D == cases[6].B.D},
		{8, cases[8].A.N*cases[8].B.D <= cases[8].B.N*cases[8].A.D},
		{11, cases[11].A.N*cases[11].B.D != cases[11].B.N*cases[11].A.D},
	}
	for _, m := range mutations {
		if rows[m.row] == strconv.FormatBool(m.wrong) {
			log.Fatalf("row %d accepted mutant", m.row)
		}
	}
	fmt.Println("Fourteen independent pinned Go and Lean fixtures reject six comparison mutations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
