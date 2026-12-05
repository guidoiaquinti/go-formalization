package adler32

import "testing"

func TestGoLeanAdler32StateReview(t *testing.T) {
	var absent *digest
	if absent.Size() != 4 || absent.BlockSize() != 4 {
		t.Fatal("neither size method may require a receiver word")
	}
	for name, call := range map[string]func(){
		"Reset": absent.Reset, "Sum32": func() { absent.Sum32() },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s unexpectedly returned on a nil receiver", name)
				}
			}()
			call()
		}()
	}

	var resetWrong, sumWrong, sizeWrong, blockWrong int
	for _, word := range []uint32{0, 0xff00a501, 0x80010000} {
		d := digest(word)
		sum := d.Sum32()
		if sum != word || uint32(d) != word {
			t.Fatalf("Sum32 from %#x = %#x, state = %#x", word, sum, d)
		}
		if sum != word&0xffff {
			sumWrong++
		}
		size := d.Size()
		if size != 4 || uint32(d) != word {
			t.Fatalf("Size = %d, state = %#x for word %#x", size, d, word)
		}
		if size != 8 {
			sizeWrong++
		}
		block := d.BlockSize()
		if block != 4 || uint32(d) != word {
			t.Fatalf("BlockSize = %d, state = %#x for word %#x", block, d, word)
		}
		if block != 1 {
			blockWrong++
		}
		d.Reset()
		if d != 1 {
			t.Fatalf("Reset from %#x produced %#x", word, d)
		}
		d.Reset()
		if d != 1 {
			t.Fatalf("second Reset from %#x produced %#x", word, d)
		}
		if d != 0 {
			resetWrong++
		}
	}
	if resetWrong != 3 || sumWrong != 2 || sizeWrong != 3 || blockWrong != 3 {
		t.Fatalf("wrong mutation mismatch counts: Reset=%d Sum32=%d Size=%d BlockSize=%d",
			resetWrong, sumWrong, sizeWrong, blockWrong)
	}
	t.Logf("mutant mismatches: Reset=%d Sum32=%d Size=%d BlockSize=%d",
		resetWrong, sumWrong, sizeWrong, blockWrong)
}
