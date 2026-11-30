package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span = [2]uint64
type fixture struct {
	Offset, Query, Count uint64
	Ranges               []span
	Want                 string
}
type observation struct {
	index               int
	contains, found     bool
	address             uint64
	removed             span
	lastTotal, cutTotal uint64
	afterLast, afterCut []span
}
type literal struct {
	query, count uint64
	ranges       []span
	result       observation
}

func main() {
	small := []span{{3, 7}, {11, 16}, {30, 31}}
	long := []span{{1, 3}, {5, 7}, {9, 11}, {13, 15}, {17, 19}, {21, 23}, {25, 27}, {29, 31}, {33, 35}, {37, 39}}
	clippedLast := append(append([]span(nil), long[:9]...), span{37, 38})
	cases := []literal{
		{0, 0, nil, observation{}},
		{2, 0, small, observation{0, false, true, 3, span{31, 31}, 10, 0, small, nil}},
		{3, 1, small, observation{1, true, true, 3, span{30, 31}, 9, 0, small[:2], nil}},
		{6, math.MaxUint64, small, observation{1, true, true, 6, span{30, 31}, 9, 3, small[:2], []span{{3, 6}}}},
		{7, 1, small, observation{1, false, true, 11, span{30, 31}, 9, 4, small[:2], small[:1]}},
		{11, 0, small, observation{2, true, true, 11, span{31, 31}, 10, 4, small, small[:1]}},
		{13, 1, small, observation{2, true, true, 13, span{30, 31}, 9, 6, small[:2], []span{{3, 7}, {11, 13}}}},
		{31, 1, small, observation{3, false, false, 0, span{30, 31}, 9, 10, small[:2], small}},
		{17, 1, long, observation{5, true, true, 17, span{38, 39}, 19, 8, clippedLast, long[:4]}},
		{23, 1, long, observation{6, false, true, 25, span{38, 39}, 19, 12, clippedLast, long[:6]}},
	}
	const amd64Offset = 0xffff800000000000
	native := uint64(0)
	if runtime.GOARCH == "amd64" {
		native = amd64Offset
	}
	f, err := os.CreateTemp("", "go-lean-addr-list-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want []string
	var altered [][]string
	for _, offset := range []uint64{0, amd64Offset} {
		point := func(r span) string { return fmt.Sprintf("%d:%d", offset+r[0], offset+r[1]) }
		layout := func(total uint64, ranges []span) string {
			out := make([]string, len(ranges))
			for i, r := range ranges {
				out[i] = point(r)
			}
			return fmt.Sprintf("%d:%s", total, strings.Join(out, ","))
		}
		for _, c := range cases {
			r := c.result
			greater, removed := "0:false", point(r.removed)
			if r.found {
				greater = fmt.Sprintf("%d:true", offset+r.address)
			}
			if len(c.ranges) == 0 {
				greater, removed = "fatal", "0:0"
			}
			receipt := fmt.Sprintf("%d|%t|%s|%s|%s|%s", r.index, r.contains, greater, removed, layout(r.lastTotal, r.afterLast), layout(r.cutTotal, r.afterCut))
			want = append(want, receipt)
			wrongFound := "0:false"
			if greater == wrongFound {
				wrongFound = fmt.Sprintf("%d:true", offset+c.query)
			}
			wrongRemoved := point(span{r.removed[0], r.removed[1] + 1})
			if len(c.ranges) == 0 {
				wrongRemoved = point(span{0, 1})
			}
			alternatives := []string{
				fmt.Sprint(r.index + 1), fmt.Sprint(!r.contains), wrongFound,
				wrongRemoved, layout(r.lastTotal+1, r.afterLast), layout(r.cutTotal+1, r.afterCut),
			}
			var mutants []string
			for column, replacement := range alternatives {
				changed := strings.Split(receipt, "|")
				changed[column] = replacement
				mutants = append(mutants, strings.Join(changed, "|"))
			}
			altered = append(altered, mutants)
			fmt.Fprint(&input, offset, " ", c.query, " ", c.count)
			for _, bounds := range c.ranges {
				fmt.Fprint(&input, " ", bounds[0], " ", bounds[1])
			}
			fmt.Fprintln(&input)
			if offset == native {
				must(enc.Encode(fixture{offset, c.query, c.count, c.ranges, receipt}))
			}
		}
	}
	must(f.Close())
	rejected := 0
	for i, got := range check.LeanRows("godiff-runtime-address-range-list", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, literal %q", i, got, want[i])
		}
		for _, wrong := range altered[i] {
			if got == wrong {
				log.Fatalf("row %d matched altered output %q", i, wrong)
			}
			rejected++
		}
	}
	must(os.Setenv("GOLEAN_ADDRESS_RANGE_LIST_REVIEW", f.Name()))
	const dir = "difftest/runtime/address-range-list/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAddressRangeListReview", dir+"export_test.go", dir+"range_test.go", dir+"range_review_test.go"))
	fmt.Printf("passed %d Lean and %d native literal address range observations; rejected %d altered outputs\n", len(want), len(cases), rejected)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
