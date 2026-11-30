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

type row struct {
	Text string
	Want string
}

func main() {
	rows := []struct {
		text   string
		want   bool
		reject bool
	}{
		{"", true, false},
		{"range", true, false},
		{"_0", true, false},
		{"0_", false, true},
		{"٠_", false, true},
		{"_٠", true, false},
		{"𐐀z", true, false},
		{"𐐀𝟠", true, false},
		{"𝟠𐐀", false, true},
		{"é", true, false},
		{"e\u0301", false, true},
		{"x²", false, true},
		{"xⅣ", false, true},
		{"\u212a_9", true, false},
		{"字\x00", false, true},
		{"a\xff", false, true},
		{"a\xc0\xaf", false, true},
		{"a\xed\xa0\x80", false, true},
		{"a\xf0\x9f", false, true},
		{"a\uFFFD", false, true},
	}
	f, err := os.CreateTemp("", "golean-valid-name-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(row{Text: r.text, Want: strconv.FormatBool(r.want)}))
		fmt.Fprint(&input, 1)
		for i := range len(r.text) {
			fmt.Fprint(&input, " ", r.text[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_VALID_NAME", f.Name()))
	must(os.Setenv("GOLEAN_VALID_NAME_LITERAL_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanValidName", "difftest/go/types/valid-name/testdata/name_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-valid-name", len(rows), &input) {
		r := rows[i]
		if got != strconv.FormatBool(r.want) || got == strconv.FormatBool(r.reject) {
			log.Fatalf("row %d %q: Lean %q, want %t, reject %t", i, r.text, got, r.want, r.reject)
		}
	}
	fmt.Printf("%d literal valid-name controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
