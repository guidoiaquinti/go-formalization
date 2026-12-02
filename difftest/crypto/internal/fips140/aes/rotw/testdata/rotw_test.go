package aes

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanAESRotw(t *testing.T) {
	fixture, err := os.Open(os.Getenv("GOLEAN_AES_ROTW"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	reader := bufio.NewReader(fixture)
	for row := 0; ; row++ {
		var word, want uint32
		count, err := fmt.Fscan(reader, &word, &want)
		if count == 0 && err == io.EOF {
			if row != 52028 {
				t.Fatalf("read %d cases, want 52028", row)
			}
			break
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if got := rotw(word); got != want {
			t.Fatalf("rotw(%#08x) = %#08x, want %#08x", word, got, want)
		}
	}
}
