package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Start, Count int
	Text         string
	ScalarBatch  bool
	Want         string
}

func main() {
	var rows []fixture
	var wire bytes.Buffer
	var scalars int
	for _, interval := range [][2]int{{0, 0xd800}, {0xe000, unicode.MaxRune + 1}} {
		for start := interval[0]; start < interval[1]; start += 4096 {
			count := min(4096, interval[1]-start)
			rows = append(rows, fixture{Start: start, Count: count, ScalarBatch: true})
			fmt.Fprintln(&wire, 0, start, count)
			scalars += count
		}
	}
	add := func(value string) {
		rows = append(rows, fixture{Text: value})
		fmt.Fprint(&wire, 1)
		for _, b := range []byte(value) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	fragments := []string{"", "var", "_", "9", "λ", "３", "क", "\u0301", "𐐨", "😀", "\x00", "\xff", "\xe2", "\x82", "\xc0\xaf", "\xed\xa0\x80"}
	for _, first := range fragments {
		for _, second := range fragments {
			for _, third := range fragments {
				add(first + second + third)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 10000 {
			n := rng.Intn(30)
			b := make([]byte, n)
			_, _ = rng.Read(b)
			add(string(b))
		}
	}
	f, err := os.CreateTemp("", "golean-valid-name-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, result := range check.LeanRows("godiff-go-types-valid-name", len(rows), &wire) {
		rows[i].Want = result
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_VALID_NAME_LITERAL_COUNT"))
	must(os.Setenv("GOLEAN_VALID_NAME", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanValidName", "difftest/go/types/valid-name/testdata/name_test.go"))
	fmt.Printf("%d Unicode scalars in both positions, 4096 fragment rows and 30000 seeded byte strings\n", scalars)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
