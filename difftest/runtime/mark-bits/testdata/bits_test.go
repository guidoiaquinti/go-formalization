package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanMarkBits(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_MARK_BITS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := range 256 * 256 {
		var row struct {
			Byte, Mask uint8
			Index      uint64
			Want       string
		}
		if err := decoder.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		marked, set, ordinary, cleared, offset, mask, index := runtime.GoLeanMarkBits(&[2]uint8{row.Byte}, row.Mask, uintptr(row.Index))
		got := fmt.Sprintf("%t %d %d %d %d %d %d", marked, set, ordinary, cleared, offset, mask, index)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
