package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Root, Nested, Line, Col, EndLine, EndCol int
	Path, Want                               string
}

func main() {
	const prior = ":0,0,0,0:112"
	const unnamed = "file://__unnamed__"
	const prefixPath = "$GOROOT/a b"
	const expandedPath = "/tool root/a b"
	win := 0
	fixedSlash, slashURI := "/a\\b", "file:///a%5Cb"
	wrongSlash := "/a/b"
	if os.PathSeparator == '\\' {
		win = 1
		fixedSlash, slashURI = "/a/b", "file:///a/b"
		wrongSlash = "/a\\b"
	}
	start := loc("file:///tool%20root/a%20b", "7,255,9,4")
	end := loc(unnamed, "9,4,7,255")
	label := ":" + wire("inlineLoc")
	cases := []fixture{
		{0, 0, 0, 0, 0, 0, "", row("", "__unnamed__", "file:", false, loc(unnamed, "0,0,0,0"), prior)},
		{1, 2, 7, 299, 9, 4, prefixPath,
			row(prefixPath, expandedPath, "file://$GOROOT/a%20b", false, start, prior+"/"+start+label+"/"+end+label)},
		{0, 0, 3, 2, 6, 8, "/C:x", row("/C:x", "/C:x", "file:///C:x", true, loc("file:///C:x", "3,2,6,8"), prior)},
		{0, 0, 3, 2, 6, 8, "/a\\b", row(fixedSlash, "/a\\b", slashURI, false, loc(slashURI, "3,2,6,8"), prior)},
	}
	var input strings.Builder
	f, err := os.CreateTemp("", "golean-review-logopt-paths-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", win, c.Root, c.Nested, c.Line, c.Col, c.EndLine, c.EndCol)
		for i := range len(c.Path) {
			fmt.Fprintf(&input, " %d", c.Path[i])
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_LOGOPT_PATHS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/logopt", "TestGoLeanLogoptPaths",
		"difftest/cmd/compile/logopt-paths/testdata/paths_test.go"))
	var mismatches [6]int
	for i, got := range check.LeanRows("godiff-compiler-logopt-paths", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		brokenSlash := fields[0]
		if i == 3 {
			brokenSlash = wire(wrongSlash)
		}
		mutants := [6]string{brokenSlash, wire(cases[i].Path), wire("file:" + cases[i].Path),
			"false", loc(unnamed, "0,0,0,0"), prior}
		for j := range mutants {
			if fields[j] != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [6]int{1, 2, 3, 1, 3, 1}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func row(fixed, rooted, uri string, drive bool, location, related string) string {
	return strings.Join([]string{wire(fixed), wire(rooted), wire(uri), strconv.FormatBool(drive), location, related}, "|")
}

func loc(uri, positions string) string {
	return wire(uri) + ":" + positions
}

func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
