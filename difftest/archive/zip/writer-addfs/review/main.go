package main

import (
	"archive/zip"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"testing/fstest"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Target, Payload int
	Want                  string
}

func main() {
	const success = "0|a,d/,d/b,d/c,z|a,d/b,d/c,z|a,d/b,d/c,z"
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{1, 5, 2, "1|||"}, success},
		{fixture{2, 1, 2, "2|a,d/|a|a"}, "2|a|a|a"},
		{fixture{3, 2, 2, "3|a,d/|a|a"}, "3|a,d/,d/b|a|a"},
		{fixture{4, 2, 2, "4|a,d/|a|a"}, "4|a,d/,d/b|a|a"},
		{fixture{5, 3, 2, "5|a,d/,d/b|a,d/b|a,d/b"}, "5|a,d/,d/b,d/c|a,d/b|a,d/b"},
		{fixture{6, 2, 2, "6|a,d/,d/b|a,d/b|a"}, "6|a,d/,d/b|a,d/b|a,d/b"},
		{fixture{7, 2, 2, "7|a,d/,d/b|a,d/b|a,d/b"}, "7|a,d/,d/b|a,d/b|a"},
		{fixture{8, 2, 2, success}, "8|a,d/,d/b|a,d/b|a,d/b"},
		{fixture{9, 2, 2, "9|a,d/,d/b|a,d/b|a,d/b"}, success},
	}
	file, err := os.CreateTemp("", "golean-writer-addfs-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.Mode, row.Target, row.Payload)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_ADDFS", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterAddFS", "difftest/archive/zip/writer-addfs/testdata/addfs_test.go"))
	for i, got := range check.LeanRows("godiff-zip-writer-addfs", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.wrong {
			log.Fatalf("case %d: got %q, want %q", i, got, row.Want)
		}
	}
	checkRoundTrip()
	log.Printf("%d literal walk receipts rejected %d altered outcomes; ZIP round trip passed", len(rows), len(rows))
}

func checkRoundTrip() {
	tree := fstest.MapFS{
		"b/child": {Mode: 0640, Data: []byte{1, 0, 255}},
		"b":       {Mode: fs.ModeDir | 0750},
		"a":       {Mode: fs.ModeDir | 0700},
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	must(w.AddFS(tree))
	must(w.Close())
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	must(err)
	if len(r.File) != 3 {
		log.Fatalf("round trip got %d entries", len(r.File))
	}
	for i, entry := range []struct {
		name   string
		mode   fs.FileMode
		method uint16
		data   []byte
	}{
		{"a/", fs.ModeDir | 0700, zip.Store, nil},
		{"b/", fs.ModeDir | 0750, zip.Store, nil},
		{"b/child", 0640, zip.Deflate, []byte{1, 0, 255}},
	} {
		f := r.File[i]
		if f.Name != entry.name || f.Mode() != entry.mode || f.Method != entry.method {
			log.Fatalf("round trip entry %d: got %q %v %d", i, f.Name, f.Mode(), f.Method)
		}
		reader, err := f.Open()
		must(err)
		got, err := io.ReadAll(reader)
		must(err)
		must(reader.Close())
		if !bytes.Equal(got, entry.data) {
			log.Fatalf("round trip payload %q: %x", f.Name, got)
		}
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
