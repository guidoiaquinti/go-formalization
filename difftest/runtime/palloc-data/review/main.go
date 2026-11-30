package main

import (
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
	Index, Count     uint
	Words, Scavenged [8]uint64
	Want             string
}

func main() {
	const all = math.MaxUint64
	words := [8]uint64{1, 0xf000000000000000, 3, 4, all, 7, 99, 0x5000}
	scavenged := [8]uint64{all, all, 8, all, all, 23, 0, all}
	fixtures := []fixture{
		{Index: 0, Count: 1, Words: words, Scavenged: scavenged},
		{Index: 63, Count: 2, Words: words, Scavenged: scavenged},
		{Index: 65, Count: 190, Words: words, Scavenged: scavenged},
		{Index: 128, Count: 384, Words: words, Scavenged: scavenged},
		{Index: 511, Count: 1, Words: words, Scavenged: scavenged},
		{Index: 0, Count: 512, Words: words, Scavenged: scavenged},
		{Index: 64, Count: 64, Words: words, Scavenged: scavenged},
	}
	f, err := os.CreateTemp("", "go-lean-palloc-data-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	format := func(allocated, scavenged [8]uint64) string {
		fields := make([]string, 0, 16)
		for _, bitmap := range [2][8]uint64{allocated, scavenged} {
			for _, word := range bitmap {
				fields = append(fields, strconv.FormatUint(word, 10))
			}
		}
		return strings.Join(fields, ",")
	}
	allAllocated := [8]uint64{all, all, all, all, all, all, all, all}
	var altered []string
	for i := range fixtures {
		c := &fixtures[i]
		// Build a reference state by updating one page at a time.
		a, s := c.Words, c.Scavenged
		for page := c.Index; page < c.Index+c.Count; page++ {
			mask := uint64(1) << (page % 64)
			a[page/64] |= mask
			s[page/64] &^= mask
		}
		allReceipt := format(allAllocated, [8]uint64{})
		c.Want = format(a, s) + "|" + allReceipt
		altered = append(altered, format(a, c.Scavenged)+"|"+format(allAllocated, c.Scavenged))
		fmt.Fprint(&input, c.Index, " ", c.Count)
		for _, bitmap := range [2][8]uint64{c.Words, c.Scavenged} {
			for _, word := range bitmap {
				fmt.Fprint(&input, " ", word)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-palloc-data", len(fixtures), strings.NewReader(input.String())) {
		if got != fixtures[i].Want || got == altered[i] {
			log.Fatalf("row %d failed the reference or matched the unmodified-scavenge alternative", i)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_PALLOC_DATA_REVIEW", f.Name()))
	const dir = "difftest/runtime/palloc-data/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPallocDataReview", dir+"export_test.go", dir+"data_review_test.go"))
	fmt.Printf("passed %d literal page updates and rejected %d altered results\n", len(fixtures), len(fixtures))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
