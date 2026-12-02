package aes

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func invokeRoundToBlock(c *CTR) (panicValue any) {
	defer func() { panicValue = recover() }()
	RoundToBlock(c)
	return nil
}

func TestGoLeanRoundToBlock(t *testing.T) {
	if value := invokeRoundToBlock(nil); value == nil {
		t.Fatal("nil receiver did not panic")
	} else if _, ok := value.(runtime.Error); !ok {
		t.Fatalf("nil receiver panicked with %v", value)
	}

	f, err := os.Open(os.Getenv("GOLEAN_AES_ROUND_TO_BLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for row := 0; ; row++ {
		var offset, want uint64
		var overflow int
		count, err := fmt.Fscan(reader, &offset, &want, &overflow)
		if count == 0 && err == io.EOF {
			if row != 51064 {
				t.Fatalf("read %d cases, want 51064", row)
			}
			break
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		c := CTR{offset: offset}
		var wantPanic any
		if overflow == 1 {
			wantPanic = "crypto/aes: counter overflow"
		}
		panicValue := invokeRoundToBlock(&c)
		if c.offset != want || panicValue != wantPanic {
			t.Fatalf("offset %d: got offset %d and panic %v, want %d and %v",
				offset, c.offset, panicValue, want, wantPanic)
		}
	}
}
