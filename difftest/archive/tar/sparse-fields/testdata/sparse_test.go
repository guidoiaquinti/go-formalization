package tar

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSparseFields(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_SPARSE_INPUT"))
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
		var length, capacity, selected, offset, base, step, stored int
		if _, err := fmt.Sscan(row, &length, &capacity, &selected, &offset, &base, &step, &stored); err != nil {
			t.Fatal(err)
		}
		var header block
		for i := range header {
			header[i] = byte(base + i*step)
		}
		array := sparseArray(header[:length:capacity])
		entry := array.entry(selected)
		views := [][]byte{entry, array.isExtended(), entry.offset(), entry.length()}
		results := make([]string, len(views))

		for i, view := range views {
			if len(view) == 0 {
				t.Fatalf("profile %d: empty field %d", profiles, i)
			}
			start := -1
			for j := range header {
				if &view[0] == &header[j] {
					start = j
					break
				}
			}
			if start < 0 {
				t.Fatalf("profile %d: field %d does not alias header", profiles, i)
			}
			index := offset % len(view)
			before := view[index]
			view[index] = ^before
			results[i] = fmt.Sprintf("%d %d %d %d %d", start, len(view), cap(view), before, header[start+index])
			view[index] = before
		}
		for i := 148; i < 156; i++ {
			header[i] = byte(stored)
		}
		u, s := header.computeChecksum()
		got := fmt.Sprintf("%d | %s | %d %d", array.maxEntries(), strings.Join(results, " | "), u, s)
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 50820 {
		t.Fatalf("read %d profiles, want 50820", profiles)
	}
}
