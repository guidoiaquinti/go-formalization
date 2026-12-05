package tar

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanSparseInvert(t *testing.T) {
	var rows strings.Builder
	record := func(size int64, source []sparseEntry, spare int) {
		t.Helper()
		var input []sparseEntry
		if source != nil {
			input = make([]sparseEntry, len(source), len(source)+spare)
			copy(input, source)
			for i := len(input); i < cap(input); i++ {
				input[:cap(input)][i] = sparseEntry{Offset: -1, Length: -1}
			}
		}
		if !validateSparseEntries(input, size) {
			t.Fatalf("invalid source fixture at size %d: %v", size, source)
		}
		before := slices.Clone(input[:cap(input)])
		starts := []int64{0}
		var ends []int64
		fmt.Fprint(&rows, size)
		for _, entry := range source {
			fmt.Fprintf(&rows, " %d %d", entry.Offset, entry.Length)
			if entry.Length != 0 {
				ends = append(ends, entry.Offset)
				starts = append(starts, entry.Offset+entry.Length)
			}
		}
		var expected []sparseEntry
		for i, stop := range ends {
			if start := starts[i]; start < stop {
				expected = append(expected, sparseEntry{Offset: start, Length: stop - start})
			}
		}
		last := starts[len(starts)-1]
		expected = append(expected, sparseEntry{Offset: last, Length: size - last})
		observed := invertSparseEntries(input, size)
		if !slices.Equal(observed, expected) {
			t.Fatalf("size %d source %v: got %v, want %v", size, source, observed, expected)
		}
		written := min(len(expected), cap(input))
		backing := input[:cap(input)]
		if !slices.Equal(backing[:written], expected[:written]) || !slices.Equal(backing[written:], before[written:]) {
			t.Fatalf("size %d source %v: unexpected original backing contents %v", size, source, backing)
		}
		if cap(input) > 0 {
			sameBacking := &observed[0] == &backing[0]
			fits := len(expected) <= cap(input)
			if sameBacking != fits || (fits && cap(observed) != cap(input)) {
				t.Fatalf("size %d source %v: output alias=%t and capacity=%d, fit=%t", size, source, sameBacking, cap(observed), fits)
			}
		}
		fmt.Fprintf(&rows, "|%d", len(observed))
		for _, entry := range observed {
			fmt.Fprintf(&rows, " %d %d", entry.Offset, entry.Length)
		}
		fmt.Fprintln(&rows)
	}
	for _, fixture := range []struct {
		size    int64
		entries []sparseEntry
		spare   int
	}{
		{0, nil, 0},
		{9, []sparseEntry{}, 2},
		{7, []sparseEntry{{1, 0}, {2, 0}, {7, 0}}, 0},
		{9, []sparseEntry{{0, 9}}, 0},
		{9, []sparseEntry{{0, 1}, {1, 3}, {4, 5}}, 1},
		{9, []sparseEntry{{2, 3}}, 0},
		{9, []sparseEntry{{2, 3}}, 2},
		{9, []sparseEntry{{2, 3}, {5, 0}, {6, 3}}, 2},
		{1 << 40, []sparseEntry{{0, 1}, {1<<40 - 2, 2}}, 0},
	} {
		record(fixture.size, fixture.entries, fixture.spare)
	}
	edges := []int64{0, 0, 0, 1, 2, 511, 512, 513, 1024}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			var end int64
			entries := make([]sparseEntry, random.IntN(10))
			for i := range entries {
				start := end + edges[random.IntN(len(edges))]
				length := edges[random.IntN(len(edges))]
				entries[i] = sparseEntry{Offset: start, Length: length}
				end = start + length
			}
			size := end + edges[random.IntN(len(edges))]
			record(size, entries, random.IntN(3))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TAR_SPARSE_INVERT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
