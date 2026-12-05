package fnv

import (
	"bytes"
	"testing"
)

func TestGoLeanFNVSumReview(t *testing.T) {
	s32, s32a := sum32(0x80123405), sum32a(0x058001fe)
	s64, s64a := sum64(0xf012034506780900), sum64a(0x0080fe0102040610)
	s128 := sum128{0xfe0123456789abcd, 0x0011223344556688}
	s128a := sum128a{0x8001030507090b0d, 0x00feceac8a684624}
	controls := []struct {
		name string
		sum  func([]byte) []byte
		want []byte
	}{
		{"sum32.Sum", s32.Sum, []byte{0x80, 0x12, 0x34, 0x05}},
		{"sum32a.Sum", s32a.Sum, []byte{0x05, 0x80, 0x01, 0xfe}},
		{"sum64.Sum", s64.Sum, []byte{0xf0, 0x12, 0x03, 0x45, 0x06, 0x78, 0x09, 0x00}},
		{"sum64a.Sum", s64a.Sum, []byte{0x00, 0x80, 0xfe, 0x01, 0x02, 0x04, 0x06, 0x10}},
		{"sum128.Sum", s128.Sum, []byte{0xfe, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x88}},
		{"sum128a.Sum", s128a.Sum, []byte{0x80, 0x01, 0x03, 0x05, 0x07, 0x09, 0x0b, 0x0d, 0x00, 0xfe, 0xce, 0xac, 0x8a, 0x68, 0x46, 0x24}},
	}
	var reversedFailures, discardedPrefixFailures, swappedLimbFailures int
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			prefix := []byte{0xff, 0, 0x5c}
			want := append(bytes.Clone(prefix), c.want...)
			got := c.sum(prefix)
			if !bytes.Equal(got, want) || !bytes.Equal(prefix, []byte{0xff, 0, 0x5c}) {
				t.Fatalf("Sum(prefix) = %x, prefix = %x, want %x and ff005c", got, prefix, want)
			}
			if !bytes.Equal(c.sum(nil), c.want) {
				t.Fatal("Sum(nil) must return the original digest bytes")
			}
			reversed := bytes.Clone(got)
			for i, j := len(prefix), len(reversed)-1; i < j; i, j = i+1, j-1 {
				reversed[i], reversed[j] = reversed[j], reversed[i]
			}
			if !bytes.Equal(reversed, want) {
				reversedFailures++
			}
			if !bytes.Equal(got[len(prefix):], want) {
				discardedPrefixFailures++
			}
			if len(c.want) == 16 {
				swapped := append(bytes.Clone(prefix), got[len(prefix)+8:]...)
				swapped = append(swapped, got[len(prefix):len(prefix)+8]...)
				if !bytes.Equal(swapped, want) {
					swappedLimbFailures++
				}
			}
		})
	}
	if reversedFailures != 6 || discardedPrefixFailures != 6 || swappedLimbFailures != 2 {
		t.Fatalf("mutant mismatch counts: reversed=%d discarded prefix=%d swapped limbs=%d", reversedFailures, discardedPrefixFailures, swappedLimbFailures)
	}
	t.Log("six fixed wire vectors passed and rejected reversed bytes (6), discarded prefixes (6), and swapped limbs (2)")
}
