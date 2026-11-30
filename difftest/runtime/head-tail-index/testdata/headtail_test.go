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

func TestGoLeanHeadTailIndex(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_HEAD_TAIL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			H, T        uint32
			X, Old, New uint64
			Want        string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no packed index fixtures")
			}
			t.Logf("pinned runtime passed %d packed-index receipts", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		packed, head, tail, high, low, loaded, ok, after, inc, dec, reset := runtime.GoLeanHeadTailIndex(row.H, row.T, row.X, row.Old, row.New)
		got := fmt.Sprintf("%d|%d|%d|%d,%d|%d|%t,%d|%d|%d|%d", packed, head, tail, high, low, loaded, ok, after, inc, dec, reset)
		if got != row.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, row, got, row.Want)
		}
	}
}
