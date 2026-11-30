package suffixarray

import (
	"bytes"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type readSliceFixture struct {
	Chunk    []byte
	Slots    []uint64
	Entries  []uint64
	MaxIndex uint64
	Wide     bool
}

func TestGoLeanReadSlice(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_READ_SLICE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c readSliceFixture
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no test cases")
			}
			t.Logf("%d canonical chunks agree with Go", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var dst ints
		if c.Wide {
			dst.int64 = make([]int64, len(c.Slots))
		} else {
			dst.int32 = make([]int32, len(c.Slots))
		}
		for j, v := range c.Slots {
			dst.set(j, int64(v))
		}
		r := bytes.NewReader(append(c.Chunk, 0x5a))
		n, err := readSlice(r, make([]byte, bufSize), dst, c.MaxIndex)
		if err != nil || n != len(c.Entries) || r.Len() != 1 {
			t.Fatalf("case %d: got count %d, unread %d, error %v; want count %d, unread 1, nil", i, n, r.Len(), err, len(c.Entries))
		}
		for j, old := range c.Slots {
			want := old
			if j < len(c.Entries) {
				want = c.Entries[j]
			}
			if got := uint64(dst.get(j)); got != want {
				t.Fatalf("case %d slot %d: got %d, want %d", i, j, got, want)
			}
		}
	}
}
