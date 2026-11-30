package suffixarray

import (
	"bytes"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type indexReadFixture struct {
	Data                    []byte
	Offsets                 []int
	Wire                    []byte
	OldLen, Capacity, Width int
	Threshold, WantWidth    int
	Reuse                   bool
}

func TestGoLeanIndexRead(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIXARRAY_INDEX_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	originalThreshold := maxData32
	t.Cleanup(func() { maxData32 = originalThreshold })
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c indexReadFixture
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no test cases")
			}
			t.Logf("%d canonical index streams agree with Go", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		maxData32 = c.Threshold
		var x Index
		if c.Width != 0 {
			x.data = make([]byte, c.OldLen, c.Capacity)
			if c.Width == 1 {
				x.sa.int32 = make([]int32, c.OldLen, c.Capacity)
			} else {
				x.sa.int64 = make([]int64, c.OldLen, c.Capacity)
			}
		}
		for j := range x.data[:cap(x.data)] {
			x.data[:cap(x.data)][j] = 0x5a
		}
		for j := range x.sa.int32[:cap(x.sa.int32)] {
			x.sa.int32[:cap(x.sa.int32)][j] = -1
		}
		for j := range x.sa.int64[:cap(x.sa.int64)] {
			x.sa.int64[:cap(x.sa.int64)][j] = -1
		}
		old := x
		reader := bytes.NewReader(c.Wire)
		if err := x.Read(reader); err != nil {
			t.Fatalf("case %d: Read returned %v", i, err)
		}
		if reader.Len() != 2 || !bytes.Equal(x.data, c.Data) || x.sa.len() != len(c.Offsets) {
			t.Fatalf("case %d: unread=%d, data len=%d, suffix length=%d", i, reader.Len(), len(x.data), x.sa.len())
		}
		for j, want := range c.Offsets {
			if got := x.sa.get(j); got != int64(want) {
				t.Fatalf("case %d suffix %d: got %d, want %d", i, j, got, want)
			}
		}
		width := 0
		if x.sa.int32 != nil {
			width = 1
		}
		if x.sa.int64 != nil {
			if width != 0 {
				t.Fatalf("case %d: both representations are active", i)
			}
			width = 2
		}
		if width != c.WantWidth {
			t.Fatalf("case %d: got width profile %d, want %d", i, width, c.WantWidth)
		}
		wantCap := len(c.Data)
		if c.Reuse {
			wantCap = c.Capacity
		}
		if cap(x.data) != wantCap || cap(x.sa.int32)+cap(x.sa.int64) != wantCap {
			t.Fatalf("case %d: got data cap %d and index cap %d, want %d", i, cap(x.data), cap(x.sa.int32)+cap(x.sa.int64), wantCap)
		}
		if wantCap > 0 && c.Capacity > 0 {
			dataAlias := &x.data[:cap(x.data)][0] == &old.data[:cap(old.data)][0]
			indexAlias := false
			if width == 1 && old.sa.int32 != nil {
				indexAlias = &x.sa.int32[:cap(x.sa.int32)][0] == &old.sa.int32[:cap(old.sa.int32)][0]
			}
			if width == 2 && old.sa.int64 != nil {
				indexAlias = &x.sa.int64[:cap(x.sa.int64)][0] == &old.sa.int64[:cap(old.sa.int64)][0]
			}
			if dataAlias != c.Reuse || indexAlias != c.Reuse {
				t.Fatalf("case %d: got data alias %t and index alias %t, want both %t", i, dataAlias, indexAlias, c.Reuse)
			}
		}
	}
}
