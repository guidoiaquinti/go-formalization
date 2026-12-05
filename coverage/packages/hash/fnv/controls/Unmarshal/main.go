package main

import (
	"bytes"
	"encoding"
	"errors"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
)

const (
	identifier = "hash/fnv: invalid hash state identifier"
	size       = "hash/fnv: invalid hash state size"
)

func checkErrors(h hash.Hash, decode func([]byte) error, marker []byte) error {
	prior := h.Sum(nil)
	for _, test := range []struct {
		input []byte
		want  string
	}{
		{[]byte("fnx"), identifier},
		{marker, size},
	} {
		err := decode(test.input)
		if err == nil || err.Error() != test.want {
			return fmt.Errorf("decode(%x) error = %v, want %q", test.input, err, test.want)
		}
		if got := h.Sum(nil); !bytes.Equal(got, prior) {
			return fmt.Errorf("decode(%x) changed state from %x to %x", test.input, prior, got)
		}
	}
	return nil
}

func main() {
	variants := []struct {
		name string
		hash hash.Hash
	}{
		{"sum32", fnv.New32()}, {"sum32a", fnv.New32a()},
		{"sum64", fnv.New64()}, {"sum64a", fnv.New64a()},
		{"sum128", fnv.New128()}, {"sum128a", fnv.New128a()},
	}
	for i, variant := range variants {
		h := variant.hash
		decode := h.(encoding.BinaryUnmarshaler).UnmarshalBinary
		marker := []byte{'f', 'n', 'v', byte(i + 1)}
		want := []byte{0x81, 0x02, 0xfa, 0x34, 0x55, 0x06, 0x57, 0x68, 0x71, 0x82, 0x93, 0xa4, 0xb5, 0xc6, 0xd7, 0xe8}[:h.Size()]
		if err := decode(append(bytes.Clone(marker), want...)); err != nil || !bytes.Equal(h.Sum(nil), want) {
			log.Fatalf("%s: valid frame returned %x, %v; want %x, nil", variant.name, h.Sum(nil), err, want)
		}
		if err := checkErrors(h, decode, marker); err != nil {
			log.Fatalf("%s: %v", variant.name, err)
		}
		lengthFirst := func(input []byte) error {
			if len(input) != len(marker)+h.Size() {
				return errors.New(size)
			}
			return decode(input)
		}
		if err := checkErrors(h, lengthFirst, marker); err == nil {
			log.Fatalf("%s: length-first mutant survived", variant.name)
		}
		fmt.Printf("%s: exact payload and error checks passed; length-first mutant rejected\n", variant.name)
	}
}
