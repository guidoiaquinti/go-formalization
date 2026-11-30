package flate

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"testing"
)

type tokenWriterFixture struct {
	Bits                             uint64
	NBits, NBytes, Error, Sink, Salt int
	Tokens                           []uint32
	Want                             string
}

func tokenWriterCodes(salt, count int) []hcode {
	codes := make([]hcode, count)
	for i := range codes {
		width := 1 + (i*7+salt)%15
		value := (i*29 + salt*17) % (1 << width)
		codes[i] = hcode(value<<8 | width)
	}
	return codes
}

func checkTokenWriterTape(t *testing.T, c tokenWriterFixture, w *huffmanBitWriter, lit, off []hcode) {
	t.Helper()
	var want []byte
	add := func(value uint64, width int) {
		for i := range width {
			want = append(want, byte(value>>i)&1)
		}
	}
	emit := func(code hcode) { add(uint64(code>>8), int(uint8(code))) }
	add(c.Bits, c.NBits)
	// RFC 1951 starts and extra-bit counts for the 29 length and
	// 30 distance codes. The stored match fields are relative to 3 and 1.
	lengthStart := [29]uint32{3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258}
	lengthWidth := [29]int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0}
	distanceStart := [30]uint32{1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577}
	distanceWidth := [30]int{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13}
	interval := func(starts []uint32, key uint32) int {
		last := 0
		for i, base := range starts {
			if base <= key {
				last = i
			}
		}
		return last
	}
	for _, word := range c.Tokens {
		if word <= 256 {
			emit(lit[word])
			continue
		}
		lenValue := uint32(uint8(word>>22)) + 3
		distValue := uint32(uint16(word)) + 1
		li := interval(lengthStart[:], lenValue)
		di := interval(distanceStart[:], distValue)
		emit(lit[257+li])
		add(uint64(lenValue-lengthStart[li]), lengthWidth[li])
		emit(off[di])
		add(uint64(distValue-distanceStart[di]), distanceWidth[di])
	}
	var data []byte
	for _, write := range w.writer.(*dynamicSink).writes {
		data = append(data, write...)
	}
	data = append(data, w.bytes[:w.nbytes]...)
	var got []byte
	for _, value := range data[c.NBytes:] {
		for i := range 8 {
			got = append(got, value>>i&1)
		}
	}
	for i := range w.nbits {
		got = append(got, byte(w.bits>>i)&1)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("RFC bit tape got %v, want %v", got, want)
	}
}

func TestGoLeanTokenWriter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_TOKEN_WRITER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c tokenWriterFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d token emission observations", i)
				return
			}
			t.Fatal(err)
		}
		w := newHuffmanBitWriter(&dynamicSink{mode: c.Sink})
		w.bits, w.nbits, w.nbytes = c.Bits, uint8(c.NBits), uint8(c.NBytes)
		w.prevHeader = 19
		w.bytes[0], w.bytes[245], w.bytes[263] = 165, 90, 255
		if c.Error != 0 {
			w.err = errDynamicSink
		}
		tokens := make([]token, len(c.Tokens))
		for j, word := range c.Tokens {
			tokens[j] = token(word)
		}
		lits, offs := tokenWriterCodes(c.Salt, 289), tokenWriterCodes(c.Salt+1, 32)
		w.writeTokens(tokens, lits, offs)
		if got := dynamicReceipt(w); got != c.Want {
			t.Fatalf("case %d: Go got %q, Lean predicted %q", i, got, c.Want)
		}
		if w.err == nil {
			checkTokenWriterTape(t, c, w, lits, offs)
		}
	}
}
