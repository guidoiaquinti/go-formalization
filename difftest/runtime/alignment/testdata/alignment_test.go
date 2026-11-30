package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanAlignment(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ALIGNMENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var row struct {
			N, A uint64
			Want string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no alignment cases")
			}
			t.Logf("both pinned runtime helpers matched %d cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%d|%t", runtime.GoLeanAlignUp(uintptr(row.N), uintptr(row.A)),
			runtime.GoLeanIsPowerOfTwo(uintptr(row.A)))
		if got != row.Want {
			t.Fatalf("alignment row %d (%#x, %#x): Go = %q, want %q", i, row.N, row.A, got, row.Want)
		}
	}
}
