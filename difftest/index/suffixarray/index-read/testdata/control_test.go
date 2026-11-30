package suffixarray

import (
	"bytes"
	"io"
	"slices"
	"testing"
)

func TestGoLeanIndexReadControl(t *testing.T) {
	// Signed-varint headers encode the text length (3), then the lengths
	// of the two chunks (11 and 12). The sorted suffix offsets are 2, 0, 1.
	wire := []byte{
		6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 'a', 'b', 'a',
		22, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2,
		24, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
		0xb7, 0x5a,
	}
	read := func(inclusiveShrink bool) (int, int, bool, bool) {
		data := make([]byte, 6)
		offsets := make([]int32, 6)
		x := Index{data: data, sa: ints{int32: offsets}}
		if inclusiveShrink && 2*3 <= cap(x.data) {
			// Emulate the inclusive shrink rule by starting the read with
			// empty storage. This forces the same fresh allocation branch.
			x = Index{}
		}
		r := bytes.NewReader(wire)
		if err := x.Read(r); err != nil {
			t.Fatal(err)
		}
		if string(x.data) != "aba" || !slices.Equal(x.sa.int32, []int32{2, 0, 1}) || x.sa.int64 != nil {
			t.Fatalf("unexpected index text=%q offsets=%v wide=%v", x.data, x.sa.int32, x.sa.int64)
		}
		tail, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(tail, []byte{0xb7, 0x5a}) {
			t.Fatalf("trailing bytes = %x, %v", tail, err)
		}
		return cap(x.data), cap(x.sa.int32), &x.data[0] == &data[0], &x.sa.int32[0] == &offsets[0]
	}
	if textCap, indexCap, textAlias, indexAlias := read(false); textCap != 6 || indexCap != 6 || !textAlias || !indexAlias {
		t.Fatalf("pinned Go capacities %d/%d and aliases %t/%t, want 6/6 and true/true", textCap, indexCap, textAlias, indexAlias)
	}
	if textCap, indexCap, textAlias, indexAlias := read(true); textCap != 3 || indexCap != 3 || textAlias || indexAlias {
		t.Fatalf("inclusive-shrink mutant capacities %d/%d and aliases %t/%t, want 3/3 and false/false", textCap, indexCap, textAlias, indexAlias)
	}
	t.Log("pinned Go reused both buffers at the exact half-capacity boundary; mutant allocated both")
}
