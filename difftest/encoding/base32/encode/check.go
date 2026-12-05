package main

import (
	"bytes"
	"encoding/base32"
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type variant struct {
	alphabet string
	padding  rune
	encoding *base32.Encoding
}

// Construct quintets bit by bit, independent of the five-byte packing loop.
func (v variant) reference(data []byte) []byte {
	var result []byte
	for start := 0; start < len(data)*8; start += 5 {
		index := 0
		for i := start; i < start+5; i++ {
			index *= 2
			if i < len(data)*8 {
				index += int(data[i/8] >> (7 - i%8) & 1)
			}
		}
		result = append(result, v.alphabet[index])
	}
	for v.padding != base32.NoPadding && len(result)%8 != 0 {
		result = append(result, byte(v.padding))
	}
	return result
}

func render(data []byte) string {
	var row bytes.Buffer
	fmt.Fprint(&row, len(data))
	for _, b := range data {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func main() {
	high := make([]byte, 32)
	for i := range high {
		high[i] = byte(192 + i)
	}
	const standard = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	const hex = "0123456789ABCDEFGHIJKLMNOPQRSTUV"
	variants := []variant{
		{standard, '=', base32.StdEncoding},
		{hex, base32.NoPadding, base32.HexEncoding.WithPadding(base32.NoPadding)},
		{hex, '=', base32.HexEncoding},
		{string(high), 128, base32.NewEncoding(string(high)).WithPadding(128)},
	}
	var input bytes.Buffer
	var expected []string
	observe := func(i int, data, initial []byte) {
		v := variants[i]
		before := bytes.Clone(data)
		prefix := bytes.Clone(initial)
		want := v.reference(data)
		destination := bytes.Repeat([]byte{0x5a}, len(want)+3)
		v.encoding.Encode(destination, data)
		appended := v.encoding.AppendEncode(initial, data)
		encodedString := v.encoding.EncodeToString(data)
		wantAppend := append(bytes.Clone(prefix), want...)
		if !bytes.Equal(destination[:len(want)], want) || !bytes.Equal(destination[len(want):], []byte{0x5a, 0x5a, 0x5a}) ||
			!bytes.Equal(appended, wantAppend) || encodedString != string(want) ||
			!bytes.Equal(data, before) || !bytes.Equal(initial, prefix) {
			log.Fatalf("variant %d data %x prefix %x: Encode=%x Append=%x String=%x want %x",
				i, data, prefix, destination, appended, encodedString, want)
		}
		fmt.Fprintf(&input, "%d %d", i, len(prefix))
		for _, data := range [][]byte{prefix, data} {
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		expected = append(expected, render(want)+" / "+render(wantAppend)+" / "+render(want))
	}
	for i := range variants {
		observe(i, nil, nil)
		for b := range 256 {
			observe(i, []byte{byte(b)}, []byte{0, 255})
			observe(i, []byte{byte(b), byte(255 - b)}, nil)
			observe(i, []byte{byte(b), byte(255 - b), 0x55}, nil)
			observe(i, []byte{byte(b), byte(255 - b), 0x55, 0xaa}, nil)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			n := j % 11
			initial := make([]byte, n, n+24*(j%2))
			data := make([]byte, random.IntN(40))
			for _, buf := range [][]byte{initial, data} {
				for k := range buf {
					buf[k] = byte(random.Uint32())
				}
			}
			observe(random.IntN(len(variants)), data, initial)
		}
	}
	for i, got := range check.LeanRows("godiff-base32-encode", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d Base32 encoding profiles per declaration\n", len(expected))
}
