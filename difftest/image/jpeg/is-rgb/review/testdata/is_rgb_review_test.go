package jpeg

import "testing"

func TestGoLeanJPEGIsRGBReview(t *testing.T) {
	mismatches := 0
	for flags := range 4 {
		for transform := range 256 {
			for matches := range 8 {
				var d decoder
				d.jfif = flags&1 != 0
				d.adobeTransformValid = flags&2 != 0
				d.adobeTransform = uint8(transform)
				for i, id := range [3]uint8{'R', 'G', 'B'} {
					if matches&(1<<i) != 0 {
						d.comp[i].c = id
					}
				}
				adobeRGB := flags&2 != 0 && transform == 0
				want := flags&1 == 0 && (adobeRGB || matches == 7)
				if got := d.isRGB(); got != want {
					t.Fatalf("flags %d, transform %d, component matches %d: Go %v, want %v", flags, transform, matches, got, want)
				}
				// Mutant consults Adobe's transform before JFIF.
				mutant := adobeRGB || (flags&1 == 0 && matches == 7)
				if mutant != want {
					mismatches++
				}
			}
		}
	}
	if mismatches != 8 {
		t.Fatalf("Adobe-first mutant mismatches = %d, want 8", mismatches)
	}
	t.Logf("8,192 metadata cases agreed with Go; Adobe-first mutant failed %d cases", mismatches)
}
