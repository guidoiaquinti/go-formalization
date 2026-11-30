package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type nameInfo struct {
	text, fold string
	exported   bool
}

type fixture struct {
	P, Q         int
	Name, Lookup string
	Fold         bool
	Want         string
}

func code(s string) string {
	values := make([]string, len(s))
	for i := range len(s) {
		values[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(values, ",")
}

func main() {
	names := []nameInfo{
		{"", "", false}, {"Alpha", "alpha", true}, {"alpha", "alpha", false},
		{"_Alpha", "_alpha", false}, {"9Z", "9z", false}, {"A\x00", "a\x00", true},
		{"a\x00", "a\x00", false}, {"É", "é", true}, {"é", "é", false},
		{"K", "k", true}, {"k", "k", false}, {"K", "k", true},
		{"S", "s", true}, {"s", "s", false}, {"ſ", "s", false},
		{"Σ", "σ", true}, {"σ", "σ", false}, {"ς", "σ", false},
		{"ǅ", "ǆ", false}, {"Ǆ", "ǆ", true}, {"ǆ", "ǆ", false},
		{"𐐀", "𐐨", true}, {"𐐨", "𐐨", false},
		{"\xff", "�", false}, {"\x80", "�", false}, {"�", "�", false},
		{"\xff\x80", "��", false}, {"\xc3Z", "�z", false},
	}
	qualifiers := []string{"_", "_", "alpha/a", "alpha/a", "beta/b"}
	f, err := os.CreateTemp("", "golean-object-id-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var input bytes.Buffer
	var wants []string
	for p, path := range qualifiers {
		for q, lookupPath := range qualifiers {
			pkgEqual := (p == 0 && q == 0) || (p != 0 && q != 0 && path == lookupPath)
			for _, name := range names {
				full := name.text
				if !name.exported {
					full = path + "." + full
				}
				for _, query := range names {
					for fold := range 2 {
						matches := (name.text == query.text && (name.exported || pkgEqual)) ||
							(fold == 1 && name.fold == query.fold)
						want := fmt.Sprintf("%t|%s|%t|%s|%t|%t", name.exported, code(full), name.exported, code(full), matches, pkgEqual)
						wants = append(wants, want)
						must(enc.Encode(fixture{p, q, name.text, query.text, fold == 1, want}))
						fmt.Fprint(&input, p, " ", q, " ", fold, " ", len(name.text))
						for i := range len(name.text) {
							fmt.Fprint(&input, " ", int(name.text[i]))
						}
						for i := range len(query.text) {
							fmt.Fprint(&input, " ", int(query.text[i]))
						}
						fmt.Fprintln(&input)
					}
				}
			}
		}
	}
	must(writer.Flush())
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-object-id", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive object identifier rows match compiled Lean\n", len(wants))
	must(os.Setenv("GOLEAN_OBJECT_ID", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanObjectID", "difftest/go/types/object-id/testdata/object_id_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
