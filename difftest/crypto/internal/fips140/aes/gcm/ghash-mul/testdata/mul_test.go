package gcm

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanGhashMul(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GHASH_MUL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for row := 0; ; row++ {
		var x, y uint32
		var want uint64
		count, err := fmt.Fscan(reader, &x, &y, &want)
		if count == 0 && err == io.EOF {
			if row != 52027 {
				t.Fatalf("read %d cases, want 52027", row)
			}
			break
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if got := ghashMul(x, y); got != want {
			t.Fatalf("ghashMul(%#x, %#x) = %#x, want %#x", x, y, got, want)
		}
	}
}
