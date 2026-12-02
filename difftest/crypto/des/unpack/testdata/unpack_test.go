package des

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanDESUnpack(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_UNPACK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	rows := 0
	for scanner.Scan() {
		var word, want uint64
		if _, err := fmt.Fscan(strings.NewReader(scanner.Text()), &word, &want); err != nil {
			t.Fatalf("row %d: %v", rows, err)
		}
		if got := unpack(word); got != want {
			t.Fatalf("unpack(%#x): got %#x, want %#x", word, got, want)
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51068 {
		t.Fatalf("got %d profiles, want 51068", rows)
	}
}
