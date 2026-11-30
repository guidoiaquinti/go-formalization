package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span = [2]uint64
type fixture struct {
	Mode               int
	Offset, Lo, Hi     uint64
	SourceCap, DestCap int
	Ranges             []span
	Want               string
}
type literal struct {
	source, dest, clone, afterCap int
	reuse                         bool
	total, afterTotal             uint64
	before, after                 []span
	incoming                      span
}

func main() {
	pair := []span{{3, 7}, {11, 16}}
	cases := []literal{
		{2, 1, 2, 2, false, 9, 13, pair, []span{{3, 16}}, span{7, 11}},
		{2, 2, 2, 2, true, 9, 11, pair, []span{{1, 7}, {11, 16}}, span{1, 3}},
		{2, 8, 8, 2, true, 9, 11, pair, []span{{3, 7}, {11, 18}}, span{16, 18}},
		{2, 0, 2, 4, false, 9, 11, pair, []span{{3, 7}, {8, 10}, {11, 16}}, span{8, 10}},
		{5, 1, 5, 5, false, 9, 11, pair, []span{{3, 7}, {8, 10}, {11, 16}}, span{8, 10}},
		{5, 2, 2, 5, true, 9, 10, pair, []span{{1, 2}, {3, 7}, {11, 16}}, span{1, 2}},
		{1, 0, 0, 1, true, 0, 1, nil, []span{{4, 5}}, span{4, 5}},
		{2, 3, 3, 2, true, 9, 9, pair, pair, span{8, 8}},
		{1, 3, 3, 2, true, 4, 5, pair[:1], []span{{3, 7}, {8, 9}}, span{8, 9}},
	}
	const amd64Offset = 0xffff800000000000
	native := uint64(0)
	if runtime.GOARCH == "amd64" {
		native = amd64Offset
	}
	f, err := os.CreateTemp("", "go-lean-range-storage-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	fmt.Fprintln(&input, 0)
	want := []string{"16:0:"}
	wrong := []string{"0:0:"}
	must(enc.Encode(fixture{Mode: 1, Want: want[0]}))
	for _, offset := range []uint64{0, amd64Offset} {
		layout := func(capacity int, total uint64, ranges []span) string {
			parts := make([]string, len(ranges))
			for i, r := range ranges {
				parts[i] = fmt.Sprintf("%d:%d", offset+r[0], offset+r[1])
			}
			return fmt.Sprintf("%d:%d:%s", capacity, total, strings.Join(parts, ","))
		}
		for _, c := range cases {
			lo, hi := c.incoming[0], c.incoming[1]
			updated := layout(c.afterCap, c.afterTotal, c.after)
			if lo == hi {
				updated = "fatal"
			}
			clone := layout(c.clone, c.total, c.before)
			receipt := fmt.Sprintf("%s:%t|%s", clone, c.reuse, updated)
			want = append(want, receipt)
			wrong = append(wrong, fmt.Sprintf("%s:%t|%s", clone, !c.reuse, updated))
			fmt.Fprint(&input, offset, " ", c.source, " ", c.dest, " ", lo, " ", hi)
			for _, r := range c.before {
				fmt.Fprint(&input, " ", r[0], " ", r[1])
			}
			fmt.Fprintln(&input)
			if offset == native {
				must(enc.Encode(fixture{0, offset, lo, hi, c.source, c.dest, c.before, receipt}))
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-runtime-range-list-storage", len(want), strings.NewReader(input.String())) {
		if got != want[i] || got == wrong[i] {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, want[i], wrong[i])
		}
	}
	must(os.Setenv("GOLEAN_RANGE_LIST_STORAGE_REVIEW", f.Name()))
	const dir = "difftest/runtime/range-list-storage/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRangeListStorageReview", dir+"export_test.go", dir+"storage_test.go", dir+"storage_review_test.go"))
	fmt.Printf("passed %d Lean and %d native literal range storage observations\n", len(want), 1+len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
