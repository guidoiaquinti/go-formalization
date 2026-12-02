package des

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanDESKsRotate(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_KS_ROTATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	rows := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 17 {
			t.Fatalf("row %d: got %d fields, want 17", rows, len(fields))
		}
		word, err := strconv.ParseUint(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		got := ksRotate(uint32(word))
		if len(got) != 16 {
			t.Fatalf("ksRotate(%#x): got %d rounds, want 16", word, len(got))
		}
		for i, value := range got {
			if actual := strconv.FormatUint(uint64(value), 10); actual != fields[i+1] {
				t.Fatalf("ksRotate(%#x) round %d: got %s, want %s", word, i+1, actual, fields[i+1])
			}
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51036 {
		t.Fatalf("got %d profiles, want 51036", rows)
	}
}
