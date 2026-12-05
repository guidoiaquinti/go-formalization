package bzip2

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func decodeWithPanic(decoder moveToFrontDecoder, index int) (value byte, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return decoder.Decode(index), false
}

func invokeMTF[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func TestGoLeanMTFDecode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_MTF_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Symbols []byte
		Index   int
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		firstInput := bytes.Clone(tc.Symbols)
		first, firstPanic := invokeMTF(moveToFrontDecoder(firstInput).First)
		if firstPanic != (len(tc.Symbols) == 0) || (!firstPanic && first != tc.Symbols[0]) || !bytes.Equal(firstInput, tc.Symbols) {
			t.Fatalf("case %d: First() returned %d, panic=%t", i, first, firstPanic)
		}
		explicit := bytes.Clone(tc.Symbols)
		decoder, constructorPanic := invokeMTF(func() moveToFrontDecoder { return newMTFDecoder(explicit) })
		if constructorPanic != (len(explicit) > 256) {
			t.Fatalf("case %d: unexpected explicit constructor panic outcome", i)
		}
		if !constructorPanic {
			if !bytes.Equal(decoder, explicit) || (decoder == nil) != (explicit == nil) || cap(decoder) != cap(explicit) {
				t.Fatalf("case %d: constructor changed slice contents or descriptor", i)
			}
			if len(explicit) > 0 {
				decoder[0] ^= 0xff
				if explicit[0] != tc.Symbols[0]^0xff {
					t.Fatalf("case %d: constructor did not retain backing storage", i)
				}
			}
		}
		sequence, rangePanic := invokeMTF(func() moveToFrontDecoder { return newMTFDecoderWithRange(tc.Index) })
		if rangePanic != (tc.Index < 0 || tc.Index > 256) {
			t.Fatalf("case %d: unexpected range constructor panic outcome", i)
		}
		if !rangePanic {
			if sequence == nil || len(sequence) != tc.Index || cap(sequence) != tc.Index {
				t.Fatalf("case %d: invalid range slice descriptor", i)
			}
			for j, symbol := range sequence {
				if symbol != byte(j) {
					t.Fatalf("case %d: range byte %d was %d", i, j, symbol)
				}
			}
		}
		backing := append([]byte{0xa5}, tc.Symbols...)
		backing = append(backing, 0x5a)
		symbols := backing[1 : len(backing)-1]
		want := bytes.Clone(tc.Symbols)
		invalid := tc.Index < 0 || tc.Index >= len(symbols)
		var value byte
		if !invalid {
			value = want[tc.Index]
			want = slices.Insert(slices.Delete(want, tc.Index, tc.Index+1), 0, value)
		}
		got, panicked := decodeWithPanic(moveToFrontDecoder(symbols), tc.Index)
		if panicked != invalid || (!invalid && got != value) || !bytes.Equal(symbols, want) ||
			backing[0] != 0xa5 || backing[len(backing)-1] != 0x5a {
			t.Fatalf("case %d, index %d: got value=%d panic=%t backing=%x, want value=%d panic=%t slice=%x",
				i, tc.Index, got, panicked, backing, value, invalid, want)
		}
	}
}
