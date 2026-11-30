package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Query string
	Names []string
	Want  string
}

func boundaries() []fixture {
	queries := []string{"", ".", "./", "..", "../", "/", "///", "a", "a/", "a/b", "a/b/",
		"a/b/c", "b", "b/a", "./a", "../a", "../a/../b//", "x\\a", "\\..\\a", "a\xff", "\x00", "z"}
	archives := [][]string{
		nil,
		{"a"},
		{"a", "a/b", "a/b/c"},
		{"a/", "a"},
		{"a", "a/"},
		{"a/b", "a/b/c", "a/d/e", "b/a", "b/"},
		{"a/b", "a/", "a/b", "a/b/"},
		{"x\\a", "a\\b\\", "../a/b", "a/b", "\\..\\a"},
		{"//a/b", "/a", "./a", "a/", "a/x/y/z"},
		{"a", "b", "a/x", "b/x", "a/x/../y", "b/./z"},
		{"", ".", "/", "..", "../", "\\", "./a//", "a//../a", "a/", "a\xff", "\x00"},
	}
	var rows []fixture
	for _, names := range archives {
		for _, query := range queries {
			rows = append(rows, fixture{Query: query, Names: names})
		}
	}
	return rows
}

func randomName(rng *rand.Rand) string {
	parts := []string{"", ".", "..", "a", "b", "c", "dc", "\xff", "\x00", "é", "z."}
	var out strings.Builder
	for i := range rng.Intn(7) {
		if i != 0 {
			out.WriteByte("/\\"[rng.Intn(2)])
		}
		out.WriteString(parts[rng.Intn(len(parts))])
	}
	return out.String()
}

func sample(rng *rand.Rand) fixture {
	names := make([]string, rng.Intn(10))
	for i := range names {
		if i > 0 && rng.Intn(4) == 0 {
			names[i] = names[rng.Intn(i)] + []string{"", "/"}[rng.Intn(2)]
		} else {
			names[i] = randomName(rng)
		}
	}
	query := randomName(rng)
	if len(names) > 0 && rng.Intn(3) == 0 {
		query = names[rng.Intn(len(names))]
	}
	return fixture{Query: query, Names: names}
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-file-index-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		write := func(s string) {
			fmt.Fprint(&input, len(s))
			for _, b := range []byte(s) {
				fmt.Fprint(&input, " ", b)
			}
		}
		for _, c := range rows {
			write(c.Query)
			for _, name := range c.Names {
				input.WriteByte(' ')
				write(name)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-file-index", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = sample(rng)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_INDEX", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanZipFileIndex",
		"difftest/archive/zip/file-index/testdata/index_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
