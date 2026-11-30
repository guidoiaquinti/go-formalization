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
	Query string
	Names []string
	Want  string
}

func wire(text string) string {
	cells := make([]string, len(text))
	for i := range cells {
		cells[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(cells, ",")
}

func record(name, attrs string) string { return wire(name) + ":" + attrs }

func main() {
	nested := strings.Join([]string{record("a", "0:0:1"), record("a/b", "2:0:1"), record("a/b/c", "3:0:0")}, ";")
	root := strings.Join([]string{record("a", "1:0:1"), record("z", "-:1:0"), record("z/x", "0:0:0"), record("z/y", "2:0:0")}, ";")
	backslash := record("a", "-:1:0") + ";" + record("a/b", "0:0:0")
	missing := record("a", "0:0:0") + ";" + record("z", "-:1:0") + ";" + record("z/y", "1:0:0")
	cases := []fixture{
		{"..", nil, wire("..") + "||-|0:0"},
		{"a", []string{"a", "a/", "a/b", "a/b/c"}, wire("a") + "|" + nested + "|0|1:2"},
		{"a/", []string{"a", "a/x"}, wire("a") + "|" + record("a", "0:0:1") + ";" + record("a/x", "1:0:0") + "|-|2:2"},
		{".", []string{"z/x", "a", "z/y", "a/", "/"}, wire(".") + "|" + root + "|root|0:2"},
		{"a/b", []string{"a\\b"}, wire("a/b") + "|" + backslash + "|1|2:2"},
		{"a\\b", []string{"a\\b"}, wire("a/b") + "|" + backslash + "|-|2:2"},
		{"x", []string{"a", "z/y"}, wire("x") + "|" + missing + "|-|2:2"},
	}
	file, err := os.CreateTemp("", "golean-zip-file-index-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	writeName := func(name string) {
		fmt.Fprint(&input, len(name), " ")
		for _, b := range []byte(name) {
			fmt.Fprint(&input, b, " ")
		}
	}
	for _, c := range cases {
		writeName(c.Query)
		for _, name := range c.Names {
			writeName(name)
		}
		fmt.Fprintln(&input)
		must(encoder.Encode(c))
	}
	must(file.Close())
	rows := check.LeanRows("godiff-zip-file-index", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, col int
		wrong    string
	}{
		{0, 0, ""},           // erase the bare parent marker
		{5, 0, wire("a\\b")}, // preserve a backslash
		{1, 1, strings.Replace(nested, record("a", "0:0:1"), record("a", "1:1:1"), 1)}, // later duplicate wins
		{3, 1, strings.Replace(root, record("z", "-:1:0")+";", "", 1)},                 // skip synthesized directory
		{3, 2, "-"},   // omit the root sentinel
		{5, 2, "1"},   // normalize the lookup name
		{1, 3, "1:3"}, // include a deeper descendant
		{6, 3, "0:0"}, // return an empty slice at position zero
	}
	for _, m := range mutations {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.col, m.wrong)
		}
	}
	must(os.Setenv("GOLEAN_ZIP_FILE_INDEX", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanZipFileIndex", "difftest/archive/zip/file-index/testdata/index_test.go"))
	fmt.Printf("ZIP file index: %d fixed Go and Lean fixtures rejected %d altered outputs\n", len(cases), len(mutations))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
