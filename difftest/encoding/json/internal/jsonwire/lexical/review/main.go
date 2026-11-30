package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bytes           []byte
	Allocated       bool
	Suffix          byte
	Flags, Incoming uint
	Want            string
}

func main() {
	type item struct {
		input           string
		allocated       bool
		suffix          byte
		flags, incoming uint
		want            string
		field           int
		alternative     string
	}
	rows := []item{
		{"", false, 0, 0, 0, "|0|false||0|0|0|0|false|0|true|true", 2, "true"},
		{"", true, ' ', 3, 4, "|0|false||0|0|0|0|false|7|false|false", 9, "4"},
		{" \t", false, '\t', 4, 8, "|2|true|32|0|0|0|0|true|12|true|true", 3, ""},
		{"x\f \n", false, '\n', 1, 2, "120,12|0|true|120,12,32|0|0|0|0|true|3|false|true", 0, "120"},
		{" \vx", false, 'x', 2, 1, "32,11,120|1|true|32,11|0|0|0|0|true|3|true|false", 1, "2"},
		{"xx", false, 'x', 0, 0, "120,120|0|true|120|0|0|0|0|false|0|true|true", 3, ""},
		{"nullx", false, 'x', 0, 0, "110,117,108,108,120|0|true|110,117,108,108|4|0|0|0|false|0|true|true", 4, "0"},
		{"fals", false, 's', 0, 0, "102,97,108,115|0|true|102,97,108|0|0|0|0|false|0|true|true", 5, "4"},
		{"false!", false, '?', 0, 0, "102,97,108,115,101,33|0|false|102,97,108,115,101,33|0|5|0|0|false|0|true|true", 5, "0"},
		{"true.", false, '.', 0, 0, "116,114,117,101,46|0|true|116,114,117,101|0|0|4|0|false|0|true|true", 6, "0"},
		{"True", false, 'e', 0, 0, "84,114,117,101|0|true|84,114,117|0|0|0|0|false|0|true|true", 6, "4"},
		{"\"a\"&", false, '&', 0, 0, "34,97,34,38|0|true|34,97,34|0|0|0|3|true|0|true|true", 7, "0"},
		{"\"<\"", false, '<', 0, 0, "34,60,34|0|false|34,60,34|0|0|0|0|true|0|true|true", 7, "3"},
		{"é\u2028", false, 0, 0, 0, "195,169,226,128,168|0|false|195,169,226,128,168|0|0|0|0|true|0|true|true", 8, "false"},
		{"\u2029", false, 0, 0, 0, "226,128,169|0|false|226,128,169|0|0|0|0|true|0|true|true", 8, "false"},
		{"\u2027", false, 0, 0, 0, "226,128,167|0|false|226,128,167|0|0|0|0|false|0|true|true", 8, "true"},
		{"\ufffd", false, 0, 0, 0, "239,191,189|0|false|239,191,189|0|0|0|0|true|0|true|true", 8, "false"},
		{"\xc0\xaf", false, 0, 0, 0, "192,175|0|false|192,175|0|0|0|0|true|0|true|true", 8, "false"},
		{"!", false, 0, 1, 4, "33|0|false|33|0|0|0|0|false|5|false|true", 10, "true"},
		{"!", false, 0, 2, 4, "33|0|false|33|0|0|0|0|false|6|true|false", 11, "true"},
	}
	f, err := os.CreateTemp("", "golean-jsonwire-lexical-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(fixture{[]byte(row.input), row.allocated, row.suffix, row.flags, row.incoming, row.want}))
		fmt.Fprint(&input, bits.UintSize, " ", row.suffix, " ", row.flags, " ", row.incoming)
		for _, b := range []byte(row.input) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_LEXICAL", f.Name()))
	const base = "difftest/encoding/json/internal/jsonwire/lexical/"
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireLexicalIndependent", base+"testdata/lexical_test.go", base+"review/testdata/identity_test.go"))
	for i, got := range check.LeanRows("godiff-jsonwire-lexical", len(rows), &input) {
		row := rows[i]
		if got != row.want || strings.Split(got, "|")[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.want, row.field, row.alternative)
		}
	}
	log.Printf("%d literal native and Lean rows rejected %d alternatives, plus four direct slice identity cases", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
