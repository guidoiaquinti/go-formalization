package gob

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func encodeBufferSpecUint(v uint64) []byte {
	if v < 128 {
		return []byte{byte(v)}
	}
	var reverse []byte
	for v > 0 {
		reverse = append(reverse, byte(v))
		v /= 256
	}
	bytes := []byte{byte(256 - len(reverse))}
	for i := len(reverse) - 1; i >= 0; i-- {
		bytes = append(bytes, reverse[i])
	}
	return bytes
}

func encodeBufferSpecInt(v int64) []byte {
	if v >= 0 {
		return encodeBufferSpecUint(uint64(v) * 2)
	}
	return encodeBufferSpecUint(uint64(-(v+1))*2 + 1)
}

func TestGoLeanGobEncodeBuffer(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_ENCODE_BUFFER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(u uint64, i int64, first byte, raw []byte, split int) {
		t.Helper()
		var b encBuffer
		b.data = b.scratch[:0]
		state := encoderState{b: &b}
		b.writeByte(first)
		part := bytes.Clone(raw[:split])
		n, err := b.Write(part)
		if n != split || err != nil {
			t.Fatalf("Write returned %d %v", n, err)
		}
		if len(part) > 0 {
			part[0] ^= 255
		}
		b.WriteString(string(raw[split:]))
		expectPrefix := append([]byte{first}, raw...)
		if b.Len() != len(expectPrefix) || !bytes.Equal(b.Bytes(), expectPrefix) {
			t.Fatalf("prefix got %x want %x", b.Bytes(), expectPrefix)
		}
		view := b.Bytes()
		view[0] ^= 255
		if b.Bytes()[0] != first^255 {
			t.Fatal("Bytes did not return backing view")
		}
		view[0] ^= 255
		prefixLen := b.Len()
		prefix := bytes.Clone(b.Bytes())
		state.encodeUint(u)
		expectUint := append(bytes.Clone(expectPrefix), encodeBufferSpecUint(u)...)
		if !bytes.Equal(b.Bytes(), expectUint) {
			t.Fatalf("uint %d encoded %x want %x", u, b.Bytes(), expectUint)
		}
		actualUint := bytes.Clone(b.Bytes())
		state.encodeInt(i)
		expect := append(expectUint, encodeBufferSpecInt(i)...)
		if b.Len() != len(expect) || !bytes.Equal(b.Bytes(), expect) {
			t.Fatalf("int %d encoded %x want %x", i, b.Bytes(), expect)
		}
		actual := bytes.Clone(b.Bytes())
		length := b.Len()
		previous := b.Bytes()
		b.Reset()
		if b.Len() != 0 || cap(b.Bytes()) != cap(previous) || &b.Bytes()[:1][0] != &previous[0] {
			t.Fatal("Reset did not retain the bounded backing allocation")
		}
		resetLen := b.Len()
		b.writeByte(254)
		if !bytes.Equal(b.Bytes(), []byte{254}) || previous[0] != 254 {
			t.Fatal("post-reset WriteByte did not reuse position zero")
		}
		fmt.Fprintf(rows, "%d %d %d %d", u, i, first, split)
		for _, v := range raw {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%d:%d:%x|%x|%d:%x|%d:%x\n", n, prefixLen, prefix, actualUint, length, actual, resetLen, b.Bytes())
	}
	unsigned := []uint64{0, 1, 126, 127, 128, 129, 255, 256, math.MaxUint64}
	signed := []int64{0, -1, 1, -64, 63, -65, 64, math.MinInt64, math.MaxInt64}
	for shift := 16; shift <= 56; shift += 8 {
		v := uint64(1) << shift
		unsigned = append(unsigned, v-1, v, v+1)
		s := int64(v / 2)
		signed = append(signed, -s-1, -s, s-1, s)
	}
	samples := [][]byte{nil, {0}, {0, 127, 128, 255}, []byte("abé"), bytes.Repeat([]byte{0xce}, 63), bytes.Repeat([]byte{0xce}, 64), bytes.Repeat([]byte{0xce}, 65)}
	for j, u := range unsigned {
		for k, i := range signed {
			data := samples[(j+k)%len(samples)]
			emit(u, i, byte(j+k), data, len(data)/2)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, rng.IntN(81))
			for k := range data {
				data[k] = byte(rng.Uint32())
			}
			shift := uint(56 - 8*(j%8))
			u := rng.Uint64() << shift >> shift
			i := int64(rng.Uint64()<<shift) >> shift
			emit(u, i, byte(rng.Uint32()), data, rng.IntN(len(data)+1))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
