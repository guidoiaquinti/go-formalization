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
	Name   string
	Method int
}

type fixture struct {
	Query   string
	Entries []entry
	Want    string
}

var profiles = [][]entry{
	nil,
	{{"a", 0}, {"p/", 0}, {"p/x", 0}, {"p/y", 0}, {"p/q/z", 0}},
	{{"./a", 0}, {"../a", 99}, {"/absolute", 0}, {"p\\x", 99}},
	{{"p", 99}, {"p/x", 0}, {"p/x/", 0}, {"q/y", 0}},
	{{"", 0}, {"é", 0}, {"nul\x00", 0}, {"\xff", 99}, {"bad", 99}},
	{{"a", 99}, {"a", 0}, {"b/", 0}, {"b", 99}},
}
var queries = []string{
	".", "", "..", "./a", "/absolute", "absolute", "a", "a/", "p", "p/", "p/x", "p/q",
	"p/q/z", "p//x", "p\\x", "p/../a", "q", "q/y", "b", "é", "\xff", "nul\x00", "bad", "missing",
}

func main() {
	file, err := os.CreateTemp("", "zip-reader-open-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		write := func(name string) {
			for _, b := range []byte(name) {
				fmt.Fprint(&input, b, " ")
			}
		}
		for _, row := range rows {
			write(row.Query)
			for _, entry := range row.Entries {
				fmt.Fprint(&input, 256, " ", entry.Method, " ")
				write(entry.Name)
			}
			// Avoid a blank tuple row for the empty archive and query.
			fmt.Fprintln(&input, 257)
		}
		for i, result := range check.LeanRows("godiff-zip-reader-open", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d reader-open fixtures\n", label, len(rows))
	}
	var fixed []fixture
	for _, entries := range profiles {
		for _, query := range queries {
			fixed = append(fixed, fixture{query, entries, ""})
		}
	}
	compare("boundaries", fixed)
	parts := []string{"a", "p", "x", "q", "y", ".", "..", "", "é", "\xff", "\\", "/", "nul\x00"}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				entries := profiles[rng.Intn(len(profiles))]
				query := queries[rng.Intn(len(queries))]
				if i%2 == 0 {
					query = parts[rng.Intn(len(parts))] + "/" + parts[rng.Intn(len(parts))]
				}
				rows[i] = fixture{query, entries, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_READER_OPEN", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanReaderOpen", "difftest/archive/zip/reader-open/testdata/open_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
