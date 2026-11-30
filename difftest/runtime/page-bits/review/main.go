package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Index, Count uint
	Mask         uint64
	Words        [8]uint64
	Want         string
}

type assignment struct {
	word  int
	value uint64
}

type witness struct {
	fixture
	bit, block, population uint64
	set, clear             []assignment
	setRange, clearRange   []assignment
	setBlock, clearBlock   []assignment
	fullRange              bool
}

const (
	top  uint64 = 1 << 63
	full uint64 = math.MaxUint64
)

func main() {
	rows := []witness{
		{
			fixture: fixture{Index: 63, Count: 66, Mask: 0xc00000000000000a, Words: [8]uint64{top + 2, 0x5555555555555555, 3, 9, 11, 13, 15, 17}},
			bit:     1, block: top + 2, population: 34,
			clear:      []assignment{{0, 2}},
			setRange:   []assignment{{1, full}},
			clearRange: []assignment{{0, 2}, {1, 0}, {2, 2}},
			setBlock:   []assignment{{0, 0xc00000000000000a}},
			clearBlock: []assignment{{0, 0}},
		},
		{
			fixture:    fixture{Index: 64, Count: 1, Mask: top + 1, Words: [8]uint64{7, top + 2, 3, 9, 11, 13, 15, 17}},
			block:      top + 2,
			set:        []assignment{{1, top + 3}},
			setRange:   []assignment{{1, top + 3}},
			setBlock:   []assignment{{1, top + 3}},
			clearBlock: []assignment{{1, 2}},
		},
		{
			fixture:    fixture{Index: 511, Count: 1, Mask: top + 3, Words: [8]uint64{7, 1, 3, 9, 11, 13, 15, 2}},
			block:      2,
			set:        []assignment{{7, top + 2}},
			setRange:   []assignment{{7, top + 2}},
			setBlock:   []assignment{{7, top + 3}},
			clearBlock: []assignment{{7, 0}},
		},
		{
			fixture: fixture{Index: 0, Count: 512, Mask: top + 1, Words: [8]uint64{255, 1, 3, 9, 11, 13, 15, 17}},
			bit:     1, block: 255, population: 25,
			clear:      []assignment{{0, 254}},
			setBlock:   []assignment{{0, top + 255}},
			clearBlock: []assignment{{0, 254}},
			fullRange:  true,
		},
		{
			fixture: fixture{Index: 127, Count: 2, Mask: 0, Words: [8]uint64{3, top + 2, 1, 9, 11, 13, 15, 17}},
			bit:     1, block: top + 2, population: 2,
			clear:      []assignment{{1, 2}},
			clearRange: []assignment{{1, 2}, {2, 0}},
		},
	}
	f, err := os.CreateTemp("", "golean-page-bits-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for i := range rows {
		r := &rows[i]
		r.Want = describe(*r)
		must(enc.Encode(r.fixture))
		fmt.Fprint(&wire, r.Index, " ", r.Count, " ", r.Mask)
		for _, word := range r.Words {
			fmt.Fprint(&wire, " ", word)
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_BITS", f.Name()))
	const dir = "difftest/runtime/page-bits/"
	must(check.TestInPackage("runtime", "TestGoLeanPageBitsIndependent", dir+"testdata/export_test.go", dir+"testdata/bits_test.go", dir+"review/testdata/bits_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-page-bits", len(rows), &wire) {
		if got != rows[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, rows[i].Want)
		}
		if i == 0 {
			checkAlternatives(got, rows[i].Want)
		}
	}
	log.Print("5 native and Lean literal rows rejected all 18 declaration alternatives")
}

func describe(r witness) string {
	replace := func(edits []assignment) [8]uint64 {
		words := r.Words
		for _, edit := range edits {
			words[edit.word] = edit.value
		}
		return words
	}
	all := [8]uint64{full, full, full, full, full, full, full, full}
	var none [8]uint64
	setRange, clearRange := replace(r.setRange), replace(r.clearRange)
	if r.fullRange {
		setRange, clearRange = all, none
	}
	set, clear, setBlock, clearBlock := replace(r.set), replace(r.clear), replace(r.setBlock), replace(r.clearBlock)
	parts := []string{number(r.bit), number(r.block), number(r.population), number(r.block)}
	for _, state := range [][8]uint64{set, clear, setRange, clearRange, all, none, setBlock, clearBlock, setRange, all, clear, clearRange, none, setBlock} {
		words := make([]string, len(state))
		for i, word := range state {
			words[i] = number(word)
		}
		parts = append(parts, strings.Join(words, ","))
	}
	return strings.Join(parts, "|")
}

func checkAlternatives(got, want string) {
	fields := strings.Split(want, "|")
	for i, field := range fields {
		next := append([]string(nil), fields...)
		if i < 4 {
			v, err := strconv.ParseUint(field, 10, 64)
			must(err)
			next[i] = number(v ^ 1)
		} else {
			words := strings.Split(field, ",")
			v, err := strconv.ParseUint(words[7], 10, 64)
			must(err)
			words[7] = number(v ^ 1)
			next[i] = strings.Join(words, ",")
		}
		if got == strings.Join(next, "|") {
			log.Fatalf("accepted alternative for field %d", i)
		}
	}
}

func number(n uint64) string { return strconv.FormatUint(n, 10) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
