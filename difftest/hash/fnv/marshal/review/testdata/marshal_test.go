package fnv

import (
	"bytes"
	"encoding"
	"testing"
)

type binaryState interface {
	encoding.BinaryAppender
	encoding.BinaryMarshaler
}

func TestGoLeanFNVMarshalReview(t *testing.T) {
	s32, s32a := sum32(0x80123405), sum32a(0x058001fe)
	s64, s64a := sum64(0xf012034506780900), sum64a(0x0080fe0102040610)
	s128 := sum128{0xfe0123456789abcd, 0x0011223344556688}
	s128a := sum128a{0x8001030507090b0d, 0x00feceac8a684624}
	controls := []struct {
		name  string
		state binaryState
		wire  string
	}{
		{"sum32", &s32, "fnv\x01\x80\x12\x34\x05"},
		{"sum32a", &s32a, "fnv\x02\x05\x80\x01\xfe"},
		{"sum64", &s64, "fnv\x03\xf0\x12\x03\x45\x06\x78\x09\x00"},
		{"sum64a", &s64a, "fnv\x04\x00\x80\xfe\x01\x02\x04\x06\x10"},
		{"sum128", &s128, "fnv\x05\xfe\x01\x23\x45\x67\x89\xab\xcd\x00\x11\x22\x33\x44\x55\x66\x88"},
		{"sum128a", &s128a, "fnv\x06\x80\x01\x03\x05\x07\x09\x0b\x0d\x00\xfe\xce\xac\x8a\x68\x46\x24"},
	}
	var markers, endian, prefixes, limbs int
	for _, c := range controls {
		t.Run(c.name, func(t *testing.T) {
			prefix := []byte{0xff, 0, 0x5c}
			packet, err := c.state.AppendBinary(prefix)
			wantPacket := append([]byte{0xff, 0, 0x5c}, c.wire...)
			if err != nil || !bytes.Equal(packet, wantPacket) {
				t.Fatalf("AppendBinary: packet=%x err=%v want=%x", packet, err, wantPacket)
			}
			if !bytes.Equal(prefix, []byte{0xff, 0, 0x5c}) {
				t.Fatalf("AppendBinary modified prefix: %x", prefix)
			}
			wire, err := c.state.MarshalBinary()
			if err != nil || string(wire) != c.wire {
				t.Fatalf("MarshalBinary: wire=%x err=%v", wire, err)
			}
			wrongMarker := bytes.Clone(wire)
			wrongMarker[3]++
			if string(wrongMarker) != c.wire {
				markers++
			}
			reversed := bytes.Clone(wire)
			for i, j := 4, len(reversed)-1; i < j; i, j = i+1, j-1 {
				reversed[i], reversed[j] = reversed[j], reversed[i]
			}
			if string(reversed) != c.wire {
				endian++
			}
			if !bytes.Equal(packet[len(prefix):], wantPacket) {
				prefixes++
			}
			if len(wire) == 20 {
				swapped := append(bytes.Clone(wire[:4]), wire[12:]...)
				swapped = append(swapped, wire[4:12]...)
				if string(swapped) != c.wire {
					limbs++
				}
			}
		})
	}
	if markers != 6 || endian != 6 || prefixes != 6 || limbs != 2 {
		t.Fatalf("mutation mismatches: marker=%d endian=%d prefix=%d limbs=%d", markers, endian, prefixes, limbs)
	}
	t.Log("six fixed binary vectors rejected wrong markers (6), reversed bytes (6), dropped prefixes (6), and swapped limbs (2)")
}
