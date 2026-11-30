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
	Mode, Capacity int
	Offset         uint
	Value          int64
	Scratch        bool
	Data           string
	Runes          []rune
	Want           string
}

func repeatedString(item string, n int) string {
	return strings.TrimSuffix(strings.Repeat(item+",", n), ",")
}

func asciiRunes(n int) []rune {
	runes := make([]rune, n)
	for i := range runes {
		runes[i] = 'A'
	}
	return runes
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{Scratch: true, Data: "\xc0\x80", Want: "2|65533:1|true:65533,65533"}, "1|65533:2|true:65533"},
		{fixture{Scratch: true, Data: "é", Want: "1|233:2|true:233"}, "2|65533:1|true:65533,65533"},
		{fixture{Data: "A", Want: "1|65533:1|false:65"}, "1|65:1|false:65"},
		{fixture{Scratch: true, Offset: ^uint(0), Want: "0|65533:0|true:"}, "0|65533:18446744073709551615|false:"},
		{fixture{Scratch: true, Data: strings.Repeat("é", 32), Want: "32|233:2|true:" + repeatedString("233", 32)}, "32|233:2|false:" + repeatedString("233", 32)},
		{fixture{Scratch: true, Data: strings.Repeat("é", 33), Want: "33|233:2|false:" + repeatedString("233", 33)}, "33|233:2|true:" + repeatedString("233", 33)},
		{fixture{Mode: 1, Capacity: 4, Value: 4294967361, Scratch: true, Want: "65|239,191,189"}, "65|65"},
		{fixture{Mode: 1, Capacity: 5, Value: 0xd800, Scratch: true, Want: "239,191,189|239,191,189"}, "237,160,128|237,160,128"},
		{fixture{Mode: 1, Capacity: 4, Value: 0x10ffff, Scratch: true, Want: "244,143,191,191|244,143,191,191"}, "239,191,189|239,191,189"},
		{fixture{Mode: 2, Scratch: true, Runes: asciiRunes(29), Want: "true:" + repeatedString("65", 29)}, "false:" + repeatedString("65", 29)},
		{fixture{Mode: 2, Scratch: true, Runes: asciiRunes(30), Want: "false:" + repeatedString("65", 30)}, "true:" + repeatedString("65", 30)},
		{fixture{Mode: 2, Scratch: true, Runes: []rune{-1, 0, 0x1f4a7}, Want: "true:239,191,189,0,240,159,146,167"}, "true:0,240,159,146,167"},
	}
	f, err := os.CreateTemp("", "golean-runtime-runes-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		flag := 0
		if r.Scratch {
			flag = 1
		}
		switch r.Mode {
		case 0:
			fmt.Fprint(&wire, 0, " ", flag, " ", r.Offset)
			for i := range len(r.Data) {
				fmt.Fprint(&wire, " ", r.Data[i])
			}
			fmt.Fprintln(&wire)
		case 1:
			fmt.Fprintln(&wire, 1, r.Value)
		case 2:
			fmt.Fprint(&wire, 2, " ", flag)
			for _, v := range r.Runes {
				fmt.Fprint(&wire, " ", v)
			}
			fmt.Fprintln(&wire)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_RUNES", f.Name()))
	const base = "difftest/runtime/runes/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRuntimeRunes", base+"export_test.go", base+"runes_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-runes", len(rows), &wire) {
		if r := rows[i]; got != r.Want || got == r.wrong {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.wrong)
		}
	}
	fmt.Printf("%d pinned runtime rune controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
