package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Name   string
	Method int
}

type fixture struct {
	Query   string
	Entries []entry
	Want    string
}

func main() {
	tree := []entry{{"a", 0}, {"d/", 0}, {"d/c", 0}, {"d/e/f", 0}, {"d/z", 99}}
	aliases := []entry{{"same", 99}, {"./same", 0}, {"p\\x", 0}, {"nil\x00", 0}}
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{".", tree, "dir:97;100"}, "dir:97;100;99;101;122;102"},
		{fixture{"d", tree, "dir:99;101;122"}, "dir:99;101;102;122"},
		{fixture{"d/e", tree, "dir:102"}, "dir:"},
		{fixture{"d/e/f", tree, "file"}, "missing"},
		{fixture{"d/z", tree, "error:99"}, "missing"},
		{fixture{"d/e/", tree, "invalid"}, "dir:102"},
		{fixture{"d/../a", tree, "invalid"}, "file"},
		{fixture{"d/\xff", tree, "invalid"}, "missing"},
		{fixture{"same", aliases, "error:99"}, "file"},
		{fixture{"p/x", aliases, "file"}, "missing"},
		{fixture{"p\\x", aliases, "missing"}, "invalid"},
		{fixture{"nil\x00", aliases, "file"}, "invalid"},
		{fixture{".", nil, "dir:"}, "missing"},
	}
	f, err := os.CreateTemp("", "golean-zip-reader-open-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	writeName := func(name string) {
		for _, b := range []byte(name) {
			fmt.Fprint(&input, b, " ")
		}
	}
	for _, c := range rows {
		must(enc.Encode(c.fixture))
		writeName(c.Query)
		for _, e := range c.Entries {
			fmt.Fprint(&input, 256, " ", e.Method, " ")
			writeName(e.Name)
		}
		fmt.Fprintln(&input, 257)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_READER_OPEN", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanReaderOpenIndependent",
		"difftest/archive/zip/reader-open/testdata/open_test.go",
		"difftest/archive/zip/reader-open/review/testdata/window_test.go"))
	for i, got := range check.LeanRows("godiff-zip-reader-open", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Printf("%d independent cases rejected %d alternatives; three exact native child windows passed", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
