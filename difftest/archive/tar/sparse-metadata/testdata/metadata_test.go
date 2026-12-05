package tar

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSparseMetadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_METADATA_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	profiles := 0
	for scanner.Scan() {
		profiles++
		row, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("profile %d has no expected result", profiles)
		}
		tokens := strings.Fields(row)
		number := func(i int) int64 {
			x, err := strconv.ParseInt(tokens[i], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			return x
		}
		pad, size := number(0), number(1)
		probe := sparseEntry{Offset: number(2), Length: number(3)}
		var entries []sparseEntry
		for i := 4; i < len(tokens); i += 2 {
			entries = append(entries, sparseEntry{Offset: number(i), Length: number(i + 1)})
		}
		got := fmt.Sprintf("%d %d %t", blockPadding(pad), probe.endOffset(), validateSparseEntries(entries, size))
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 55525 {
		t.Fatalf("read %d profiles, want 55525", profiles)
	}
}
