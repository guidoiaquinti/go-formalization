package ecdh

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanIsZero(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ECDH_IS_ZERO"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var inputs [][]byte
	if err := gob.NewDecoder(f).Decode(&inputs); err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 51290 {
		t.Fatalf("got %d profiles, want 51290", len(inputs))
	}
	// Gob encodes nil and empty slices identically.
	inputs[1] = []byte{}
	for i, input := range inputs {
		want := len(bytes.Trim(input, "\x00")) == 0
		before := bytes.Clone(input)
		if got := isZero(input); got != want || !bytes.Equal(input, before) {
			t.Fatalf("row %d: isZero(%x) = %t, want %t without mutation", i, before, got, want)
		}
	}
}
