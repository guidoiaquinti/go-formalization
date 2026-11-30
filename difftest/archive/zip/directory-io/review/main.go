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

type entry struct {
	Flags        uint8
	Name, Header string
}

type fixture struct {
	Tag, Size, Offset, Count int
	Path                     string
	Entries                  []entry
	Want                     string
}

func wire(s string) string {
	b := []byte(s)
	fields := make([]string, len(b))
	for i, c := range b {
		fields[i] = strconv.Itoa(int(c))
	}
	return strings.Join(fields, ",")
}

func main() {
	path := "dir\xff"
	read := "path:" + wire("read") + ":" + wire(path) + ":" + wire("is a directory")
	write := "plain:" + wire("zip: write to directory")
	invalid := "none:0:path:" + wire("readdir") + ":" + wire(path) + ":" + wire("invalid file name: .")
	entries := []entry{{2, "d/a", ""}, {4, "b", "d/b"}}
	cases := []fixture{
		{0, 0, 0, 1, path, nil, "nil|ok|ok|ok:1|ok|nil|none:0:eof|none:0:eof"},
		{1, 1, 0, 1, path, entries, "ok|ok|" + write + "|ok:1|ok|" + read + "|d0:1:ok|h1:2:ok"},
		{5, 1, 0, -2, path, entries, "stored:1|ok|" + write + "|stored:1:1|ok|" + read + "|d0,h1:2:ok|none:2:ok"},
		{7, 0, 0, 2, path, []entry{{2, "d/a", ""}, {2, ".", ""}},
			"ok|ok|ok|callback:1|ok|" + read + "|" + invalid + "|" + invalid},
		{10, 0, 2, 0, path, entries, "ok|ok|ok|nil:0|ok|" + read + "|none:2:ok|none:2:ok"},
		{8, 1, 1, 1, path, entries, "stored:1|ok|" + write + "|callback:1|ok|" + read + "|h1:2:ok|none:2:eof"},
	}
	file, err := os.CreateTemp("", "golean-zip-directory-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	appendBytes := func(s string) {
		for _, b := range []byte(s) {
			fmt.Fprint(&input, " ", b)
		}
	}
	for _, c := range cases {
		must(encoder.Encode(c))
		fmt.Fprint(&input, c.Tag, " ", c.Size, " ", len(c.Path), " ", c.Offset, " ", c.Count, " ", len(c.Entries))
		appendBytes(c.Path)
		for _, e := range c.Entries {
			fmt.Fprint(&input, " ", e.Flags, " ", len(e.Name), " ", len(e.Header))
			appendBytes(e.Name)
			appendBytes(e.Header)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_IO", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryIO", "difftest/archive/zip/directory-io/testdata/directory_test.go"))
	rows := check.LeanRows("godiff-zip-directory-io", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	mutations := []struct {
		row, field int
		outcome    string
	}{
		{2, 0, "eof"},
		{0, 1, "nil"},
		{0, 2, write},
		{2, 3, "ok:0"},
		{0, 4, "nil"},
		{1, 5, "eof"},
		{3, 6, strings.Replace(invalid, ":0:", ":2:", 1)},
		{5, 7, "none:2:ok"},
	}
	for _, mutation := range mutations {
		if strings.Split(rows[mutation.row], "|")[mutation.field] == mutation.outcome {
			log.Fatalf("row %d did not distinguish field %d", mutation.row, mutation.field)
		}
	}
	fmt.Println("Six pinned Go and Lean fixtures distinguished eight altered directory outcomes.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
