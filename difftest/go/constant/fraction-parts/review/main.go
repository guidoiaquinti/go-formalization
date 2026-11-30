package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw                 uint64
	X, D                int64
	Exponent, Tag, Kind int
	Want                string
}

func main() {
	powerOfTwo4096 := new(big.Int).SetBit(new(big.Int), 4096, 1).String()
	cases := []fixture{
		{0xfff0000000000000, -3, 2, -4096, 3, 3, "false|false|preserved|-3/2|unknown|unknown"},
		{0x7ff0000000000042, -4, 2, -4095, 3, 3, "true|true|preserved|-2|s:-1|b:" + powerOfTwo4096},
		{0x8000000000000001, 1, 1, 0, 3, 0, "true|true|shared|1|s:0|s:1"},
		{0x7fefffffffffffff, 1, 1, 64, 3, 3, "true|true|preserved|1|s:-9223372036854775808|s:1"},
		{0, 1, 1, 64, 3, 2, "true|true|preserved|1|b:9223372036854775808|s:1"},
		{0, -1, 2, -62, 3, 2, "true|true|preserved|-1/2|s:1|b:9223372036854775808"},
		{0, -1, 2, 4096, 3, 2, "true|false|preserved|-1/2|unknown|unknown"},
		{0, 0, 1, 0, 1, 1, "true|false|unknown|0|b:0|s:1"},
		{0, 3, 2, 0, 6, 0, "true|true|shared|3/2|panic|panic"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "constant-fraction-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, c := range cases {
		n, d := c.X, c.D
		if i == 1 {
			n, d = -2, 1
		}
		fmt.Fprintln(&input, c.Raw, c.X, n, d, c.Exponent, c.Tag, c.Kind)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FRACTION_PART_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFractionParts", "difftest/go/constant/fraction-parts/testdata/parts_test.go"))
	rows := check.LeanRows("godiff-go-constant-fraction-parts", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, mutation := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "true"}, {1, 0, "false"},
		{0, 1, "true"}, {6, 1, "true"},
		{2, 2, "preserved"}, {7, 2, "preserved"},
		{1, 3, "-2/1"}, {8, 3, "1"},
		{3, 4, "b:-9223372036854775808"}, {4, 4, "s:9223372036854775808"}, {7, 4, "s:0"},
		{5, 5, "s:9223372036854775808"}, {8, 5, "unknown"},
	} {
		if strings.Split(rows[mutation.row], "|")[mutation.col] == mutation.wrong {
			log.Fatalf("row %d column %d accepted mutant", mutation.row, mutation.col)
		}
	}
	fmt.Println("Nine fixed native and Lean rows rejected thirteen incorrect observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
