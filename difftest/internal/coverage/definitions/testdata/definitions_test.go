package coverage_test

import (
	"bytes"
	"fmt"
	"internal/coverage"
	"math"
	"math/rand"
	"os"
	"slices"
	"testing"
)

func TestGoLeanCoverageDefinitions(t *testing.T) {
	modes := []string{"<invalid>", "set", "count", "atomic", "regonly", "testmain"}
	granularities := []string{"<invalid>", "perblock", "perfunc"}
	label := func(labels []string, code int) string {
		if code >= len(labels) {
			return labels[0]
		}
		return labels[code]
	}
	var rows bytes.Buffer
	observe := func(code int, word int64, path string) {
		t.Helper()
		parsed := max(0, slices.Index(modes[1:], path)+1)
		wantID := -1
		if i := slices.Index(runtimePathIDs, path); i >= 0 {
			wantID = -2 - i
		}
		wantRound := word + ((-word)%4+4)%4
		got := fmt.Sprintf("%s %s %d %d %d", coverage.CounterMode(code), coverage.CounterGranularity(code),
			coverage.ParseCounterMode(path), coverage.Round4(int(word)), coverage.HardCodedPkgID(path))
		want := fmt.Sprintf("%s %s %d %d %d", label(modes, code), label(granularities, code),
			parsed, wantRound, wantID)
		if got != want {
			t.Fatalf("code=%d word=%d path=%q: got %q, want %q", code, word, path, got, want)
		}
		fmt.Fprintf(&rows, "%d %d", code, word)
		for i := 0; i < len(path); i++ {
			fmt.Fprintf(&rows, " %d", path[i])
		}
		fmt.Fprintf(&rows, "|%s\n", got)
	}
	names := append(slices.Clone(modes), runtimePathIDs...)
	boundaries := []int64{math.MinInt64, math.MinInt64 + 1, -5, -4, -3, -1, 0, 1, 2, 3, 4,
		math.MaxInt64 - 3, math.MaxInt64 - 2, math.MaxInt64 - 1, math.MaxInt64}
	for code := range 256 {
		name := names[code%len(names)]
		if code >= len(names) && code%2 == 0 {
			name += "\x00"
		}
		observe(code, boundaries[code%len(boundaries)], name)
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			path := make([]byte, random.Intn(40))
			random.Read(path)
			observe(random.Intn(256), int64(random.Uint64()), string(path))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_COVERAGE_DEFINITIONS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
