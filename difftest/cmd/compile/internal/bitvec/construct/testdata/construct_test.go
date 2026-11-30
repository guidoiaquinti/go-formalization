package bitvec

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanVectorConstruct(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_VECTOR_CONSTRUCT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			N, Count, Take int
			Words          []uint32
			Want           string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned constructor and bulk rows", row)
				return
			}
			t.Fatal(err)
		}
		v := New(int32(c.N))
		b := NewBulk(int32(c.N), int32(c.Count))
		if v.B == nil || b.words == nil || len(b.words) != cap(b.words) {
			t.Fatal("fresh storage geometry mismatch")
		}
		bulk := fmt.Sprintf("%d:%d:%d:%s", b.nbit, b.nword, cap(b.words), constructWire(b.words))
		copy(b.words, c.Words)
		steps := make([]string, c.Take)
		for i := range steps {
			old := b.words
			view := b.Next()
			steps[i] = constructVectorWire(view)
			if b.nword > 0 {
				if &view.B[0] != &old[0] {
					t.Fatal("bulk prefix lost its backing alias")
				}
				view.B[0] ^= 1
				if old[0] != view.B[0] {
					t.Fatal("bulk prefix write not visible")
				}
			}
			if len(b.words) > 0 && &b.words[0] != &old[b.nword] {
				t.Fatal("bulk tail lost its backing alias")
			}
			if view.B == nil || b.words == nil {
				t.Fatal("valid slicing changed nilness")
			}
		}
		got := strings.Join([]string{constructVectorWire(v), bulk, strings.Join(steps, "/"), constructWire(b.words)}, "|")
		if got != c.Want {
			t.Fatalf("row %d: pinned %q, expected %q", row, got, c.Want)
		}
	}
}

func constructVectorWire(v BitVec) string {
	return fmt.Sprintf("%d:%d:%s", v.N, cap(v.B), constructWire(v.B))
}

func constructWire(values []uint32) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = fmt.Sprint(v)
	}
	return strings.Join(out, ",")
}
