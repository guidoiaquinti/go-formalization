package tar

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanAppendSparseEntry(t *testing.T) {
	const ceiling = 1048576
	if maxSparseFileEntries != ceiling {
		t.Fatalf("pinned sparse entry limit is %d, want %d", maxSparseFileEntries, ceiling)
	}
	var rows strings.Builder
	guard := sparseEntry{Offset: -1, Length: -1}
	small := func(source []sparseEntry, spare int, entry sparseEntry) {
		t.Helper()
		var input sparseDatas
		if source != nil {
			input = make(sparseDatas, len(source), len(source)+spare)
			copy(input, source)
			for i := len(input); i < cap(input); i++ {
				input[:cap(input)][i] = guard
			}
		}
		got, err := appendSparseEntry(input, entry)
		if err != nil || len(got) != len(source)+1 || !slices.Equal(got[:len(source)], source) || got[len(source)] != entry {
			t.Fatalf("append %v to %v: got %v, %v", entry, source, got, err)
		}
		if !slices.Equal(input, source) {
			t.Fatalf("append changed the original prefix: %v", input)
		}
		if cap(input) > 0 {
			backing := input[:cap(input)]
			reused := &got[0] == &backing[0]
			if reused != (spare > 0) || (reused && (cap(got) != cap(input) || backing[len(input)] != entry)) {
				t.Fatalf("length %d cap %d: unexpected storage reuse", len(input), cap(input))
			}
			tail := len(input)
			if reused {
				tail++
			}
			for _, untouched := range backing[tail:] {
				if untouched != guard {
					t.Fatal("append overwrote a slot beyond the new element")
				}
			}
		}
		fmt.Fprintf(&rows, "0 %d %d", entry.Offset, entry.Length)
		for _, item := range source {
			fmt.Fprintf(&rows, " %d %d", item.Offset, item.Length)
		}
		fmt.Fprint(&rows, "|ok")
		for _, item := range got {
			fmt.Fprintf(&rows, " %d %d", item.Offset, item.Length)
		}
		fmt.Fprintln(&rows)
	}
	small(nil, 0, sparseEntry{0, 0})
	small([]sparseEntry{}, 0, sparseEntry{2, 1})
	small([]sparseEntry{}, 2, sparseEntry{2, 1})
	small([]sparseEntry{{1, 3}}, 0, sparseEntry{4, 0})
	small([]sparseEntry{{1, 3}, {4, 0}}, 2, sparseEntry{9, 2})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			var end int64
			input := make([]sparseEntry, random.IntN(10))
			for i := range input {
				offset, length := end+random.Int64N(1024), random.Int64N(1024)
				input[i] = sparseEntry{offset, length}
				end = offset + length
			}
			small(input, random.IntN(4), sparseEntry{end + random.Int64N(1024), random.Int64N(1024)})
		}
	}

	// Reuse a single bounded buffer for the exact cutoff checks.
	repeated, next := sparseEntry{Offset: 17}, sparseEntry{Offset: 18, Length: 1}
	backing := make(sparseDatas, ceiling+2)
	for i := range backing {
		backing[i] = repeated
	}
	for _, count := range []int{ceiling - 1, ceiling, ceiling + 1} {
		input := backing[:count]
		fmt.Fprintf(&rows, "1 %d %d %d %d %d|", next.Offset, next.Length, count, repeated.Offset, repeated.Length)
		got, err := appendSparseEntry(input, next)
		if count >= ceiling {
			if got != nil || err != errSparseTooLong {
				t.Fatalf("length %d: got result length %d and error %v", count, len(got), err)
			}
			fmt.Fprintln(&rows, "too-long")
		} else {
			if err != nil || len(got) != count+1 || got[count] != next || &got[0] != &backing[0] {
				t.Fatalf("length %d: got result length %d and error %v", count, len(got), err)
			}
			fmt.Fprintf(&rows, "ok %d %d %d %d %d\n", len(got), got[0].Offset, got[0].Length,
				got[count].Offset, got[count].Length)
			backing[count] = repeated
		}
		for i, item := range backing {
			if item != repeated {
				t.Fatalf("length %d: backing entry %d changed to %v", count, i, item)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TAR_APPEND_SPARSE_ENTRY"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
