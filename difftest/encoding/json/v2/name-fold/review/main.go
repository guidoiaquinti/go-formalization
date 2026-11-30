package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Rune                      int32
	Casing                    int8
	Insensitive, Delimiter    bool
	Name, Field, Prefix, Want string
}

func bits(b bool) int {
	if b {
		return 1
	}
	return 0

	return 0
}

func receipt(folded int, prefix, name string, match, comparison int) string {
	text := func(s string) string {
		cells := make([]string, len(s))
		for i, b := range []byte(s) {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	return fmt.Sprintf("%d|%s|%s|%d|%d", folded, text(prefix), text(name), match, comparison)
}

func main() {
	// Check the pinned orbit bound used by the Lean model across the entire range.
	for value := rune(0); value <= utf8.MaxRune; value++ {
		next, steps := unicode.SimpleFold(value), 1
		for next != value && steps <= 4 {
			next, steps = unicode.SimpleFold(next), steps+1
		}
		if next != value || steps > 4 {
			log.Fatalf("rune %U exceeds the modeled four-step fold orbit", value)
		}
	}
	rows := []struct {
		row
		reject string
	}{
		{row{Rune: 'K', Casing: 1, Name: "k_K-ſ", Field: "KKs", Prefix: "_x-", Want: receipt('K', "_x-KKS", "KKS", 1, 0)}, receipt('K', "XKKS", "KKS", 1, 0)},
		{row{Rune: 'ς', Insensitive: true, Delimiter: true, Name: "Σ", Field: "ς", Want: receipt('Σ', "Σ", "Σ", 1, 0)}, receipt('ς', "Σ", "Σ", 1, 0)},
		{row{Rune: 'ẞ', Delimiter: true, Name: "ß", Field: "ẞ", Want: receipt('ß', "ß", "ß", 0, -1)}, receipt('ẞ', "SS", "SS", 1, 1)},
		{row{Rune: -1, Name: "\xff_\xfe", Prefix: "\x00", Want: receipt(-1, "\x00��", "��", 0, 0)}, receipt(-1, "\x00�", "�", 0, 0)},
		{row{Rune: 'a', Insensitive: true, Name: "a_B-c", Field: "ABC", Want: receipt('A', "ABC", "ABC", 1, 1)}, receipt('A', "ABC", "ABC", 0, -1)},
		{row{Rune: 'a', Insensitive: true, Delimiter: true, Name: "a_B-c", Field: "ABC", Want: receipt('A', "ABC", "ABC", 0, 0)}, receipt('A', "ABC", "ABC", 1, 0)},
		{row{Rune: 'A', Casing: 2, Insensitive: true, Delimiter: true, Name: "AB", Field: "ab", Want: receipt('A', "AB", "AB", 0, 0)}, receipt('A', "AB", "AB", 1, 0)},
		{row{Rune: 'ſ', Casing: 1, Delimiter: true, Name: "ſ_K", Field: "S_k", Want: receipt('S', "SK", "SK", 1, -1)}, receipt('S', "SK", "SK", 0, 1)},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-name-fold-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprint(&input, r.Rune, " ", r.Casing, " ", bits(r.Insensitive), " ", bits(r.Delimiter))
		for _, s := range []string{r.Name, r.Field, r.Prefix} {
			fmt.Fprint(&input, " -2")
			for _, b := range []byte(s) {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_NAME_FOLD", f.Name()))
	must(os.Setenv("GOLEAN_JSONV2_NAME_FOLD_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanNameFold", "difftest/encoding/json/v2/name-fold/testdata/fold_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-name-fold", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal name fold controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
