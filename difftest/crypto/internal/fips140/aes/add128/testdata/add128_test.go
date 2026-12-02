package aes

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanAESAdd128(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_ADD128"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for row := 0; ; row++ {
		var lo, hi, x, wantLo, wantHi uint64
		count, err := fmt.Fscan(reader, &lo, &hi, &x, &wantLo, &wantHi)
		if count == 0 && err == io.EOF {
			if row != 51216 {
				t.Fatalf("read %d cases, want 51216", row)
			}
			break
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		gotLo, gotHi := add128(lo, hi, x)
		if gotLo != wantLo || gotHi != wantHi {
			t.Fatalf("add128(%#x, %#x, %#x) = (%#x, %#x), want (%#x, %#x)",
				lo, hi, x, gotLo, gotHi, wantLo, wantHi)
		}
	}
}
