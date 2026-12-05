package crc64

import "testing"

func TestGoLeanCRC64TableControl(t *testing.T) {
	t.Run("buildSlicing8Tables first direct initialization", func(t *testing.T) {
		if slicing8TableISO != nil || slicing8TableECMA != nil {
			t.Fatal("caches must be empty in the fresh test process before initialization")
		}
		buildSlicing8Tables()
		iso, ecma := slicing8TableISO, slicing8TableECMA
		if iso == nil || ecma == nil || iso == ecma {
			t.Fatal("initializer must install two distinct predefined slicing tables")
		}

		// Golden values from bitwise reflected polynomial division of
		// byte 0xA7 followed by zero, one, three or seven zero bytes.
		for _, test := range []struct {
			poly  uint64
			table *[8]Table
			want  [4]uint64
		}{
			{ISO, iso, [4]uint64{0xea10000000000000, 0x00ea100000000000, 0x000000ea10000000, 0x1b000000000000ea}},
			{ECMA, ecma, [4]uint64{0x0e21ac88218962d7, 0xec3545a6b13ec6cf, 0x1f0005396a7d5a39, 0x6e1629a1cce22ee6}},
		} {
			for i, row := range []int{0, 1, 3, 7} {
				if got := test.table[row][0xa7]; got != test.want[i] {
					t.Fatalf("polynomial %#x row %d: got %#x, want %#x", test.poly, row, got, test.want[i])
				}
			}
		}
	})
	t.Run("MakeTable wraps cached and fresh cases", func(t *testing.T) {
		iso, ecma := MakeTable(ISO), MakeTable(ECMA)
		if iso == ecma || iso != &slicing8TableISO[0] || ecma != &slicing8TableECMA[0] ||
			MakeTable(ISO) != iso || MakeTable(ECMA) != ecma {
			t.Fatal("predefined polynomials must return distinct, stable cached row-zero pointers")
		}

		const custom = ISO ^ 1
		first, second := MakeTable(custom), MakeTable(custom)
		if first == second || first == iso || first == ecma || *first != *second ||
			first[0xa7] != 0xc9f0000000000001 {
			t.Fatal("custom polynomial must return fresh tables with the correct coefficients")
		}
	})
	t.Run("makeTable does not use public caches", func(t *testing.T) {
		for _, test := range []struct{ poly, want uint64 }{
			{0, 0},
			{ISO, 0xea10000000000000},
			{ECMA, 0x0e21ac88218962d7},
			{ISO ^ 1, 0xc9f0000000000001},
		} {
			first, second := makeTable(test.poly), makeTable(test.poly)
			if first == second || first == MakeTable(test.poly) || *first != *second ||
				first[0] != 0 || first[0xa7] != test.want {
				t.Fatalf("makeTable(%#x) did not make a fresh polynomial table", test.poly)
			}
			first[0] = 1
			if second[0] != 0 {
				t.Fatal("writing one private result changed another")
			}
		}
	})
	t.Run("makeSlicingBy8Table copies row zero and advances later rows", func(t *testing.T) {
		source := Table{
			0x21: 0x123456789abcdef0,
			0xf0: 0x0102030405060708,
			0xd6: 0xf000001100223344,
		}
		original := source
		sliced := makeSlicingBy8Table(&source)
		if source != original || sliced[0] != original || &sliced[0] == &source {
			t.Fatal("row zero must copy the full input table without mutating or aliasing it")
		}
		source[0x21] = 0

		// This fixture requires two nonzero lookups before the low
		// byte selects zero entries. Merely shifting fails on row one.
		want := [8]uint64{
			0x123456789abcdef0, 0x011037527d9cbbd6, 0xf0011026525fafff, 0x00f0011026525faf,
			0x0000f0011026525f, 0x000000f001102652, 0x00000000f0011026, 0x0000000000f00110,
		}
		for row, word := range want {
			if got := sliced[row][0x21]; got != word {
				t.Fatalf("row %d: got %#x, want %#x", row, got, word)
			}
		}
		if shifted := original[0x21] >> 8; shifted == want[1] {
			t.Fatal("omitting the table lookup unexpectedly passed the row-one fixture")
		}
	})
}
