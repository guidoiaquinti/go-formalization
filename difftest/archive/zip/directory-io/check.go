package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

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

func boundaries() []fixture {
	var rows []fixture
	for tag := range 12 {
		for _, entries := range [][]entry{
			nil,
			{{2, "d/a/", ""}, {4, "b", "p/b"}, {2, "d/c/", ""}},
			{{4, "valid", "a"}, {7, "duplicate\xff", "b"}},
			{{2, "d/a/", ""}, {2, "./", ""}},
			{{2, "d/a/", ""}, {4, "other\x00", "invalid\xff"}},
			{{0, "missing file", ""}},
			{{4, "all slash", "///"}},
		} {
			for offset := 0; offset <= len(entries); offset++ {
				for _, count := range []int{-7, 0, 1, 2, 99} {
					rows = append(rows, fixture{Tag: tag, Size: tag % 3, Path: "dir\xff",
						Offset: offset, Count: count, Entries: entries})
				}
			}
		}
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-zip-directory-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		write := func(text string) {
			for _, b := range []byte(text) {
				fmt.Fprint(&input, " ", b)
			}
		}
		for _, c := range rows {
			fmt.Fprint(&input, c.Tag, " ", c.Size, " ", len(c.Path), " ", c.Offset, " ", c.Count, " ", len(c.Entries))
			write(c.Path)
			for _, e := range c.Entries {
				fmt.Fprint(&input, " ", e.Flags, " ", len(e.Name), " ", len(e.Header))
				write(e.Name)
				write(e.Header)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-directory-io", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				text := func() string {
					parts := []string{"", ".", "..", "a", "x/", "/x", "d/./", "a//", "\xff", "\x00", "\\", "é", "\xe2\x80"}
					return parts[rng.Intn(len(parts))]
				}
				n := rng.Intn(7)
				entries := make([]entry, n)
				for j := range entries {
					flags := uint8(2 + 2*rng.Intn(2))
					if i%3 == 0 {
						flags = uint8(rng.Intn(8))
					}
					entries[j] = entry{flags, text(), text()}
				}
				rows[i] = fixture{Tag: rng.Intn(12), Size: rng.Intn(17), Offset: rng.Intn(n + 1),
					Count: rng.Intn(n+7) - 3, Path: text(), Entries: entries}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_IO", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryIO",
		"difftest/archive/zip/directory-io/testdata/directory_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
