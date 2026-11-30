package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanGCBitAddress(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_GC_BIT_ADDRESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := range 60000 + 128*9*4 {
		var row struct {
			Index, Which, Free, Scan uint16
			Bytes                    [16]uint8
			Want                     string
		}
		if err := decoder.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		byteOffset, bitOffset, mask, allocOffset, allocMask, index, cache, free, newly, short := runtime.GoLeanGCBitAddress(uintptr(row.Index), row.Which, row.Free, row.Scan, &row.Bytes)
		if !short {
			t.Fatalf("row %d: guarded nil storage must short circuit", i)
		}
		got := fmt.Sprintf("%d %d %d %d %d %d %d %t %t", byteOffset, bitOffset, mask, allocOffset, allocMask, index, cache, free, newly)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
