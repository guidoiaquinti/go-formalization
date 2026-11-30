package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

//go:embed testdata/boundary_test.go
var nativeFixture []byte

func main() {
	cases := []struct {
		profile      int
		path, result string
		ok           bool
	}{
		{0, "dir/../chain/file", "dir/file", true},
		{0, "up/file", "dir/file", true},
		{0, "filelink/../dir/file", "notDirectory", false},
		{0, "cycle", "tooManyLinks", false},
		{0, "broken/file", "missing", false},
		{1, "C:/dir/../dir/file", `C:\dir\file`, true},
	}
	var model bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&model, c.profile)
		for i := range len(c.path) {
			fmt.Fprintf(&model, " %d", c.path[i])
		}
		fmt.Fprintln(&model)
	}
	var lexicalOnly, ignoreNonDirectory int
	for i, got := range check.LeanRows("godiff-path-filepath-walk-symlinks", len(cases), &model) {
		c := cases[i]
		want := c.result
		if c.ok {
			want = wirePath(c.result)
		}
		if got != want {
			log.Fatalf("model row %d: got %q want %q", i, got, want)
		}
		if c.profile == 0 && wirePath(path.Clean(c.path)) != want {
			lexicalOnly++
		}
		if c.result == "notDirectory" && wirePath(path.Clean(c.path)) != want {
			ignoreNonDirectory++
		}
	}
	if lexicalOnly != 5 || ignoreNonDirectory != 1 {
		log.Fatalf("mutation failures: lexical-only resolution=%d, ignored non-directory=%d, want 5 and 1",
			lexicalOnly, ignoreNonDirectory)
	}
	f, err := os.CreateTemp("", "golean-review-walk-symlinks-*_test.go")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.Write(nativeFixture)
	must(err)
	must(f.Close())
	const bridge = "difftest/path/filepath/walk-symlinks/testdata/bridge_test.go"
	must(check.TestInPackage("path/filepath", "TestGoLeanWalkSymlinksBoundary", bridge, f.Name()))
	fmt.Printf("walkSymlinks passed %d model rows and native Unix fixtures; mutants failed %d and %d\n",
		len(cases), lexicalOnly, ignoreNonDirectory)
}

func wirePath(path string) string {
	fields := make([]string, len(path))
	for i := range len(path) {
		fields[i] = strconv.Itoa(int(path[i]))
	}
	return "ok:" + strings.Join(fields, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
