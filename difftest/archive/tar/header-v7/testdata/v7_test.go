package tar

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanHeaderV7(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_V7_INPUT"))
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
		var offset, seed, step int
		if _, err := fmt.Sscan(row, &offset, &seed, &step); err != nil {
			t.Fatal(err)
		}
		var header headerV7
		for i := range header {
			header[i] = byte(seed + i*step)
		}
		views := [][]byte{header.name(), header.mode(), header.uid(), header.gid(), header.size(), header.modTime(), header.chksum(), header.typeFlag(), header.linkName()}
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
		if got := strings.Join(results, " | "); got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 25600 {
		t.Fatalf("read %d profiles, want 25600", profiles)
	}
}
