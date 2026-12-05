package cmerge

import (
	"fmt"
	"internal/coverage"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanCmergeCounters(t *testing.T) {
	var rows strings.Builder
	bit := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	add := func(a, b uint32) (uint32, bool) {
		if b > math.MaxUint32-a {
			return math.MaxUint32, true
		}
		return a + b, false
	}
	observe := func(set, pending bool, a, b uint32, dst, src []uint32) {
		value, overflow := SaturatingAdd(a, b)
		want, over := add(a, b)
		merger := Merger{overflow: pending}
		method := merger.SaturatingAdd(a, b)
		if value != want || overflow != over || method != want || merger.overflow != (over || pending) {
			t.Fatalf("add %d and %d pending %t: got (%d,%t) method (%d,%t)", a, b, pending, value, overflow, method, merger.overflow)
		}
		sticky := merger.overflow
		merger.overflow = pending
		merger.cmode = coverage.CtrModeCount
		if set {
			merger.cmode = coverage.CtrModeSet
		}
		wantDst := slices.Clone(dst)
		wantOverflow := pending
		mismatch := len(dst) != len(src)
		if !mismatch {
			for i, v := range src {
				if set {
					if v != 0 {
						wantDst[i] = 1
					}
				} else {
					result, over := add(wantDst[i], v)
					wantDst[i] = result
					wantOverflow = wantOverflow || over
				}
			}
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d", bit(set), bit(pending), len(dst), a, b)
		for _, counters := range [][]uint32{dst, src} {
			for _, v := range counters {
				fmt.Fprintf(&rows, " %d", v)
			}
		}
		err, reported := merger.MergeCounters(dst, src)
		if mismatch {
			wantErr := fmt.Sprintf("merging counters: len(dst)=%d len(src)=%d", len(dst), len(src))
			if err == nil || err.Error() != wantErr || reported || merger.overflow != pending {
				t.Fatalf("length mismatch: error=%v overflow=%t pending=%t", err, reported, merger.overflow)
			}
		} else if err != nil || reported != wantOverflow || merger.overflow {
			t.Fatalf("merge error=%v overflow=%t want=%t pending=%t", err, reported, wantOverflow, merger.overflow)
		}
		if !slices.Equal(dst, wantDst) {
			t.Fatalf("merged %v want %v", dst, wantDst)
		}
		fmt.Fprintf(&rows, "|%d %t %d %t %t %t %t:", value, overflow, method, sticky, err != nil, reported, merger.overflow)
		for i, v := range dst {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, v)
		}
		rows.WriteByte('\n')
	}
	for _, a := range []uint32{0, 1, 2, math.MaxUint32 / 2, 1 << 31, math.MaxUint32 - 2, math.MaxUint32 - 1, math.MaxUint32} {
		for _, b := range []uint32{0, 1, 2, math.MaxUint32 / 2, 1 << 31, math.MaxUint32 - 2, math.MaxUint32 - 1, math.MaxUint32} {
			for i := range 4 {
				observe(i%2 == 0, i >= 2, a, b, []uint32{a, 0, b}, []uint32{b, 1, a}[:2+i%2])
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			dst, src := make([]uint32, j%7), make([]uint32, j%7)
			if j%5 == 0 {
				src = append(src, 0)
			}
			for i := range dst {
				dst[i] = random.Uint32()
			}
			for i := range src {
				if j%3 != 0 {
					src[i] = random.Uint32()
				}
			}
			observe(j%2 == 0, j%3 == 0, random.Uint32(), random.Uint32(), dst, src)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CMERGE_COUNTERS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
