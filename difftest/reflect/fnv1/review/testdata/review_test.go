package reflect_test

import (
	"reflect"
	"slices"
	"testing"
)

func TestGoLeanFNV1Review(t *testing.T) {
	cases := []struct {
		seed uint32
		data []byte
		want uint32
	}{
		{0xffffffff, nil, 0xffffffff},
		{0, []byte{255}, 0xff},
		{1, []byte{255, 128, 0}, 0xf486d6cc},
		{0xffffffff, []byte{128, 255}, 0x59fe4fe8},
		{0xffffffff, []byte{255, 128}, 0xfefdbf56},
	}
	var xorFirst, signExtended, reversed int
	const prime = 16777619
	for _, c := range cases {
		if got := reflect.GoLeanFNV1(c.seed, c.data...); got != c.want {
			t.Errorf("fnv1(%#x, %v) = %#x, want %#x", c.seed, c.data, got, c.want)
		}
		x, s, r := c.seed, c.seed, c.seed
		for _, b := range c.data {
			x = (x ^ uint32(b)) * prime
			s = s*prime ^ uint32(int8(b))
		}
		for _, b := range slices.Backward(c.data) {
			r = r*prime ^ uint32(b)
		}
		if x != c.want {
			xorFirst++
		}
		if s != c.want {
			signExtended++
		}
		if r != c.want {
			reversed++
		}
	}
	if xorFirst != 4 || signExtended != 4 || reversed != 3 {
		t.Fatalf("unexpected mutant failure counts: %d / %d / %d", xorFirst, signExtended, reversed)
	}
	t.Log("5 controls passed; XOR-first, sign-extension, and reverse-order mutations failed 4, 4, and 3 controls")
}
