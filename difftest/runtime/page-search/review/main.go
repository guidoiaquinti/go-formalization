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
	Need, Start uint
	Words       [8]uint64
	Want        string
}

func main() {
	if strconv.IntSize != 64 {
		log.Fatal("literal control requires 64-bit uint")
	}
	const absent = math.MaxUint64
	allUsed := [8]uint64{absent, absent, absent, absent, absent, absent, absent, absent}
	release := func(spans ...[2]uint) [8]uint64 {
		bits := allUsed
		for _, span := range spans {
			for i := span[0]; i < span[1]; i++ {
				bits[i/64] &^= 1 << (i % 64)
			}
		}
		return bits
	}
	mixed := release([2]uint{4, 5}, [2]uint{61, 68}, [2]uint{129, 210}, [2]uint{508, 512})
	cross64 := release([2]uint{32, 96})
	pack := func(start, max, end uint64) uint64 { return start | max<<21 | end<<42 }
	cases := []struct {
		f       fixture
		want    [9]uint64
		column  int
		altered uint64
	}{
		{fixture{Need: 128, Start: 1}, [9]uint64{pack(512, 512, 512), 64, 0, 0, 0, 0, 0, 0, 0}, 3, 1},
		{fixture{Need: 128, Start: 63, Words: allUsed}, [9]uint64{0, 0, absent, absent, absent, absent, absent, absent, absent}, 1, 64},
		{fixture{Need: 129, Start: 63, Words: allUsed}, [9]uint64{0, 64, absent, absent, absent, absent, absent, absent, absent}, 1, 0},
		{fixture{Need: 7, Start: 0, Words: mixed}, [9]uint64{pack(0, 81, 4), 5, 4, 61, 4, 61, 4, 129, 4}, 5, 129},
		{fixture{Need: 65, Start: 65, Words: mixed}, [9]uint64{pack(0, 81, 4), 64, 64, 129, 64, 129, 64, 129, 64}, 8, 65},
		{fixture{Need: 513, Start: 447, Words: mixed}, [9]uint64{pack(0, 81, 4), 64, 508, absent, 508, absent, 508, absent, 508}, 4, absent},
		{fixture{Need: 1, Start: 63, Words: mixed}, [9]uint64{pack(0, 81, 4), 0, 4, 4, 4, 4, 4, 129, 4}, 2, 63},
		{fixture{Need: 64, Start: 0, Words: cross64}, [9]uint64{pack(0, 64, 0), 64, 32, 32, 32, 32, 32, absent, 32}, 7, 32},
		{fixture{Need: 1, Start: absent, Words: mixed}, [9]uint64{pack(0, 81, 4), 0, absent, absent, absent, absent, absent, absent, absent}, 0, pack(0, 80, 4)},
	}
	f, err := os.CreateTemp("", "go-lean-page-search-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for i := range cases {
		c := &cases[i]
		fields := make([]string, len(c.want))
		for j, n := range c.want {
			fields[j] = strconv.FormatUint(n, 10)
		}
		c.f.Want = strings.Join(fields, " ")
		fmt.Fprint(&input, c.f.Need, " ", c.f.Start)
		for _, w := range c.f.Words {
			fmt.Fprint(&input, " ", w)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.f))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-page-search", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got != c.f.Want || strings.Fields(got)[c.column] == strconv.FormatUint(c.altered, 10) {
			log.Fatalf("row %d: Lean %q, literal %q, altered count %d", i, got, c.f.Want, c.altered)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_SEARCH_REVIEW", f.Name()))
	const dir = "difftest/runtime/page-search/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPageSearchReview", dir+"export_test.go", dir+"search_review_test.go"))
	fmt.Printf("passed %d literal page searches and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
