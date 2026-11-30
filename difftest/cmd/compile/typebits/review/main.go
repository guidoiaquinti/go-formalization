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
	Tag, Count, Offset, Unchecked int
	Initial                       uint64
	Want                          string
}

func main() {
	cases := []struct {
		fixture
		marked uint64
	}{
		{fixture{Tag: 7, Offset: 24, Initial: 1 << 63}, 1 << 4},
		{fixture{Tag: 9, Count: 2, Offset: 248, Initial: 1 << 31}, 1<<32 | 1<<34},
		{fixture{Tag: 14, Offset: 16, Initial: 1}, 1<<3 | 1<<5 | 1<<6 | 1<<9},
		{fixture{Tag: 13, Offset: 8, Initial: 1 << 63}, 0},
		{fixture{Tag: 0, Offset: 3, Unchecked: 1, Initial: 17}, 0},
		{fixture{Tag: 9, Count: 0, Offset: 16, Initial: 4}, 0},
		{fixture{Tag: 11, Count: 2, Offset: 8, Initial: 1}, 1<<1 | 1<<3 | 1<<4 | 1<<6},
	}
	file, err := os.CreateTemp("", "compiler-typebits-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for i := range cases {
		c := &cases[i]
		out := strconv.FormatUint(c.Initial|c.marked, 10)
		checked := out
		if c.Unchecked != 0 {
			checked = "-"
		}
		c.Want = checked + "|" + out + "|" + out
		fmt.Fprintln(&input, c.Tag, c.Count, c.Offset, c.Initial, c.Unchecked)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_TYPEBITS_LAYOUT", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/typebits", "TestGoLeanTypeBitsLayout", "difftest/cmd/compile/typebits/testdata/layout_test.go"))
	rows := check.LeanRows("godiff-compiler-typebits", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    uint64
	}{
		{0, 0, 1<<63 | 1<<3}, {0, 2, 1 << 4}, {1, 2, 1<<31 | 1<<32 | 1<<33},
		{2, 0, 1 | 1<<3 | 1<<5 | 1<<6 | 1<<8}, {3, 2, 1<<63 | 1<<1}, {4, 1, 0},
		{5, 2, 4 | 1<<3}, {6, 1, 1 | 1<<1 | 1<<3 | 1<<5 | 1<<7},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == strconv.FormatUint(m.wrong, 10) {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Seven native and Lean fixtures reject eight incorrect bitmap observations.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
