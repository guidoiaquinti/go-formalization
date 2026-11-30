package main

import (
	"archive/zip"
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Input, Secure, SizeMode, Status int
	Name, Comment, Want                   string
}

func main() {
	rows := []struct {
		row         fixture
		wire, wrong string
	}{
		{fixture{Mode: 0, Input: 2, SizeMode: 1, Want: "false:4"}, "0 -1 1 1 3", "false:3"},
		{fixture{Mode: 0, Input: 2, Status: 3, Want: "false:3"}, "0 1 1 1 3", "false:2"},
		{fixture{Mode: 0, Secure: 1, Status: 1, Name: "some\\name", Want: "true:1"}, "0 1 1 1 1", "false:1"},
		{fixture{Mode: 1, Secure: 1, Status: 1, Name: "some\\name", Want: "true:1"}, "1 1 1 1 1", "false:1"},
		{fixture{Mode: 1, Input: 1, Status: 2, Want: "false:2"}, "1 1 1 1 2", "true:2"},
		{fixture{Mode: 1, Input: 2, Want: "false:5"}, "1 1 0 1 0", "false:2"},
		{fixture{Mode: 2, Want: "0"}, "2 1 1 1 0", "1"},
		{fixture{Mode: 2, Status: 1, Want: "1"}, "2 1 1 1 1", "0"},
		{fixture{Mode: 2, Status: 2, Want: "2"}, "2 1 1 1 2", "0"},
	}
	f, err := os.CreateTemp("", "golean-reader-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprintln(&wire, r.wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_READER_CONSTRUCTORS", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanReaderConstructors", "difftest/archive/zip/reader-constructors/testdata/reader_test.go"))
	for i, got := range check.LeanRows("godiff-zip-reader-constructors", len(rows), &wire) {
		if r := rows[i]; got != r.row.Want || got == r.wrong {
			log.Fatalf("row %d got %q want %q reject %q", i, got, r.row.Want, r.wrong)
		}
	}
	fmt.Printf("%d literal reader controls rejected %d altered outcomes\n", len(rows), len(rows))
	checkCleanup()
}

func checkCleanup() {
	tmp, err := os.MkdirTemp("", "golean-reader-cleanup-")
	must(err)
	defer os.RemoveAll(tmp)
	name := filepath.Join(tmp, "malformed.zip")
	must(os.WriteFile(name, []byte("malformed"), 0600))
	probe := func() {
		r, err := zip.OpenReader(name)
		if r != nil || !errors.Is(err, zip.ErrFormat) {
			log.Fatalf("malformed reader (%v,%v)", r, err)
		}
	}
	previous := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(previous)
	probe()
	fdDir := "/proc/self/fd"
	before, err := os.ReadDir(fdDir)
	if err != nil {
		fdDir = "/dev/fd"
		before, err = os.ReadDir(fdDir)
	}
	if err != nil {
		fmt.Println("descriptor enumeration unavailable")
		return
	}
	held, err := os.Open(name)
	must(err)
	withHeld, err := os.ReadDir(fdDir)
	must(err)
	must(held.Close())
	if len(withHeld) != len(before)+1 {
		log.Fatalf("descriptor probe on %s did not detect the deliberately open file", fdDir)
	}
	for range 32 {
		probe()
	}
	after, err := os.ReadDir(fdDir)
	must(err)
	if len(after) != len(before) {
		log.Fatalf("%s descriptors changed from %d to %d", fdDir, len(before), len(after))
	}
	fmt.Println("32 malformed OpenReader calls left no extra open descriptors")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
