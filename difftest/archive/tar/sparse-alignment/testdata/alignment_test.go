package tar

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanSparseAlignment(t *testing.T) {
	var rows strings.Builder
	record := func(size int64, source []sparseEntry) {
		t.Helper()
		var input []sparseEntry
		if source != nil {
			input = make([]sparseEntry, len(source), len(source)+1)
			copy(input, source)
			input[:cap(input)][len(input)] = sparseEntry{Offset: -1, Length: -1}
		}
		before := slices.Clone(input[:cap(input)])
		var expected []sparseEntry
		fmt.Fprint(&rows, size)
		for _, entry := range source {
			fmt.Fprintf(&rows, " %d %d", entry.Offset, entry.Length)
			start := (entry.Offset + 511) / 512 * 512
			endpoint := entry.Offset + entry.Length
			stop := endpoint
			if endpoint != size {
				stop = endpoint / 512 * 512
			}
			if start < stop {
				expected = append(expected, sparseEntry{Offset: start, Length: stop - start})
			}
		}
		if !validateSparseEntries(input, size) {
			t.Fatalf("invalid source fixture at size %d: %v", size, source)
		}
		observed := alignSparseEntries(input, size)
		if !slices.Equal(observed, expected) || cap(observed) != cap(input) || (observed == nil) != (input == nil) {
			t.Fatalf("size %d source %v: got %v cap %d, want %v cap %d",
				size, source, observed, cap(observed), expected, cap(input))
		}
		if cap(observed) > 0 && (&observed[:cap(observed)][0] != &input[:cap(input)][0] ||
			!slices.Equal(observed[:cap(observed)][len(observed):], before[len(observed):])) {
			t.Fatalf("size %d source %v: changed backing identity or bytes beyond compacted prefix", size, source)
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
	}{
		{0, nil},
		{0, []sparseEntry{}},
		{1024, []sparseEntry{{1, 0}, {511, 2}}},
		{513, []sparseEntry{{511, 2}}},
		{514, []sparseEntry{{511, 2}}},
		{1536, []sparseEntry{{1, 1024}, {1025, 511}}},
		{2049, []sparseEntry{{1, 4}, {5, 1019}, {1024, 512}, {1540, 509}}},
		{2048, []sparseEntry{{0, 512}, {512, 512}, {1024, 1024}}},
		{1 << 40, []sparseEntry{{1<<40 - 1025, 1025}}},
	} {
		record(fixture.size, fixture.entries)
	}
	edge := []int64{0, 1, 2, 510, 511, 512, 513, 514, 1023, 1024, 1025, 1537}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			var end int64
			entries := make([]sparseEntry, random.IntN(10))
			for i := range entries {
				start := end + edge[random.IntN(len(edge))]
				length := edge[random.IntN(len(edge))]
				if random.IntN(4) == 0 {
					length = int64(random.IntN(4096))
				}
				entries[i] = sparseEntry{Offset: start, Length: length}
				end = start + length
			}
			size := end
			if random.IntN(2) == 0 {
				size += edge[random.IntN(len(edge))]
			}
			record(size, entries)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TAR_SPARSE_ALIGNMENT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
