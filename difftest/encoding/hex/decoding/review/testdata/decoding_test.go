package hex

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestGoLeanHexDecodingReview(t *testing.T) {
	guard := []byte{0xcc, 0x7d}
	if n, err := Decode(guard[:1], []byte("00ag")); n != 1 || err != InvalidByteError('g') || !bytes.Equal(guard, []byte{0, 0x7d}) {
		t.Fatalf("Decode returned (%d, %v), array %x, want a partial write and invalid g", n, err, guard)
	}
	func() {
		defer func() {
			if recover() == nil || !bytes.Equal(guard, []byte{0xff, 0x7d}) {
				t.Fatalf("valid second pair must panic after writing only the first byte, array %x", guard)
			}
		}()
		Decode(guard[:1], []byte("ffaf"))
	}()

	small := []byte{'p', 0x7d}
	grown, err := AppendDecode(small[:1], []byte("41gg"))
	if err != InvalidByteError('g') || string(grown) != "pA" ||
		unsafe.SliceData(grown) == unsafe.SliceData(small) || small[1] != 0x7d {
		t.Fatalf("AppendDecode must reserve for both pairs and leave the old array: %x %v old %x", grown, err, small)
	}
	exact := []byte{'p', 0xd7, 0x7d}
	reused, err := AppendDecode(exact[:1], []byte("41gg"))
	if err != InvalidByteError('g') || string(reused) != "pA" ||
		unsafe.SliceData(reused) != unsafe.SliceData(exact) || exact[2] != 0x7d {
		t.Fatalf("AppendDecode must reuse an exact fit and leave the unwritten byte: %x %v old %x", reused, err, exact)
	}

	for _, f := range []struct {
		input string
		want  error
	}{{"aF9", ErrLength}, {"aF\xff", InvalidByteError(255)}} {
		got, err := DecodeString(f.input)
		if !bytes.Equal(got, []byte{0xaf}) || cap(got) != 1 || err != f.want {
			t.Fatalf("DecodeString(%q) = %x cap=%d err=%v, want af cap=1 err=%v", f.input, got, cap(got), err, f.want)
		}
	}
	got, err := DecodeString("")
	if got == nil || len(got) != 0 || err != nil {
		t.Fatal("DecodeString must return a nonnil empty slice for empty text")
	}

	for _, f := range []struct{ input, want byte }{{31, '.'}, {32, ' '}, {126, '~'}, {127, '.'}, {255, '.'}} {
		if got := toChar(f.input); got != f.want {
			t.Fatalf("toChar(%d)=%d, want %d", f.input, got, f.want)
		}
	}
	t.Log("Decode bounds/error priority, AppendDecode growth and reuse, DecodeString capacity, and toChar boundaries passed")
}
