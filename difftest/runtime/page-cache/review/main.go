package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base, Free, Scavenged, Pages uint64
	Want                         string
}
type literal struct {
	base, free, scav, pages uint64
	empty                   bool
	out                     [5]uint64
	alternative             [5]uint64
}

func main() {
	const hi = uint64(1) << 63
	const wrapBase = math.MaxUint64 - 63*8192 + 1
	cases := []literal{
		{17, 0, hi | 1, 1, true, [5]uint64{0, 0, 17, 0, hi | 1}, [5]uint64{17, 0, 17, 0, hi | 1}},
		{17, 182, 171, 1, false, [5]uint64{8209, 8192, 17, 180, 169}, [5]uint64{8192 + 17, 0, 17, 180, 169}},
		{17, 182, 171, 2, false, [5]uint64{8209, 8192, 17, 176, 169}, [5]uint64{8209, 16384, 17, 176, 169}},
		{17, 85, 255, 2, false, [5]uint64{0, 0, 17, 85, 255}, [5]uint64{17, 8192, 17, 84, 254}},
		{wrapBase, hi, hi | 1, 1, false, [5]uint64{0, 8192, wrapBase, 0, 1}, [5]uint64{0, 0, wrapBase, hi, hi | 1}},
		{29, math.MaxUint64, hi | 3, 64, false, [5]uint64{29, 24576, 29, 0, 0}, [5]uint64{0, 0, 29, math.MaxUint64, hi | 3}},
		{29, math.MaxUint64, hi | 3, 65, false, [5]uint64{0, 0, 29, math.MaxUint64, hi | 3}, [5]uint64{29, 24576, 29, 0, 0}},
		{29, math.MaxUint64, hi | 3, 128, false, [5]uint64{29, 24576, 29, 0, 0}, [5]uint64{0, 0, 29, math.MaxUint64, hi | 3}},
		{29, math.MaxUint64, hi | 3, 0, false, [5]uint64{29, 0, 29, math.MaxUint64, hi | 3}, [5]uint64{0, 0, 29, math.MaxUint64, hi | 3}},
	}
	f, err := os.CreateTemp("", "go-lean-page-cache-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want, altered []string
	render := func(r [5]uint64) string { return fmt.Sprintf("%d:%d:%d:%d:%d", r[0], r[1], r[2], r[3], r[4]) }
	for _, c := range cases {
		out, alt := render(c.out), render(c.alternative)
		receipt := fmt.Sprintf("%t|%s|%s", c.empty, out, out)
		want = append(want, receipt)
		altered = append(altered, fmt.Sprintf("%t|%s|%s", c.empty, alt, alt))
		fmt.Fprintln(&input, c.base, c.free, c.scav, c.pages)
		must(enc.Encode(fixture{c.base, c.free, c.scav, c.pages, receipt}))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-page-cache", len(want), strings.NewReader(input.String())) {
		if got != want[i] || got == altered[i] {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, want[i], altered[i])
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_CACHE_REVIEW", f.Name()))
	const dir = "difftest/runtime/page-cache/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPageCacheReview", dir+"export_test.go", dir+"cache_review_test.go"))
	fmt.Printf("passed %d literal page cache updates and rejected %d altered results\n", len(want), len(altered))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
