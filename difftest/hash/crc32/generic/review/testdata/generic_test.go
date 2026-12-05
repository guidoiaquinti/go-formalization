package crc32

import "testing"

func TestGoLeanCRC32GenericReview(t *testing.T) {
	const asymmetric = 0x80000001
	first := simpleMakeTable(asymmetric)
	second := simpleMakeTable(asymmetric)
	if first == second || first[1] != 0xff000001 || first[0x80] != 0x80000001 || first[0xa5] != 0x63000000 {
		t.Fatal("simpleMakeTable must return a fresh table with the reflected entries")
	}
	cachedCastagnoli := MakeTable(Castagnoli)
	if MakeTable(IEEE) != IEEETable || cachedCastagnoli != castagnoliTable ||
		MakeTable(Castagnoli) != cachedCastagnoli {
		t.Fatal("MakeTable must return the appropriate shared IEEE and Castagnoli tables")
	}
	custom := MakeTable(asymmetric)
	if custom == MakeTable(asymmetric) || *custom != *first {
		t.Fatal("MakeTable must allocate a fresh table for a custom polynomial")
	}

	// The initial complemented low byte is 0x87. XORing with 0x23
	// selects 0xa4, after which XORing 0xed with 0x9a selects 0x77.
	tab := &Table{0xa4: 0x11223344, 0x77: 0x80706050}
	input := []byte{0x23, 0x9a}
	original := *tab
	if got := simpleUpdate(0x12345678, tab, input); got != 0x7f9e5057 {
		t.Fatalf("simpleUpdate with independent entries = %#08x, want %#08x", got, uint32(0x7f9e5057))
	}
	mid := simpleUpdate(0x12345678, tab, input[:1])
	if got := simpleUpdate(mid, tab, input[1:]); got != 0x7f9e5057 ||
		*tab != original || input[0] != 0x23 || input[1] != 0x9a {
		t.Fatalf("split simpleUpdate = %#08x or changed its input", got)
	}
	if got := simpleUpdate(0x12345678, nil, nil); got != 0x12345678 {
		t.Fatalf("simpleUpdate on empty input = %#08x, want the starting word", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("simpleUpdate with a nil table and a byte must panic")
		}
	}()
	simpleUpdate(0x12345678, nil, []byte{0})
}
