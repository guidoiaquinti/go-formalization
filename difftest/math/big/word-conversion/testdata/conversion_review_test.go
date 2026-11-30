package big

import "testing"

func TestGoLeanWordConversionReview(t *testing.T) {
	oldLeaf := leafSize
	defer func() { leafSize = oldLeaf; cacheBase10.table = [64]divisor{} }()
	leafSize = 2
	cacheBase10.table = [64]divisor{}
	scratch := getStack()
	defer scratch.free()
	decimalPower, decimalDigits := maxPow(10)
	small := divisors(scratch, 3, 10, decimalDigits, decimalPower)
	if len(small) != 1 {
		t.Fatalf("short table length %d", len(small))
	}
	first := small[0]
	grown := divisors(scratch, 6, 10, decimalDigits, decimalPower)
	if len(grown) != 2 || &small[0] != &grown[0] || small[0].nbits != first.nbits ||
		small[0].ndigits != first.ndigits || small[0].bbb.cmp(first.bbb) != 0 {
		t.Fatal("decimal cache growth did not retain its first entry")
	}
	nondecimalPower, nondecimalDigits := maxPow(16)
	a := divisors(scratch, 6, 16, nondecimalDigits, nondecimalPower)
	b := divisors(scratch, 6, 16, nondecimalDigits, nondecimalPower)
	if len(a) != 2 || len(b) != 2 || &a[0] == &b[0] || &a[0] == &grown[0] || a[0].bbb.cmp(b[0].bbb) != 0 {
		t.Fatal("nondecimal tables share storage or differ in value")
	}
}
