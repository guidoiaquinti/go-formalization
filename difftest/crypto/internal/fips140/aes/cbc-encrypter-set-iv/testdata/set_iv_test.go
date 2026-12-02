package aes

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func invokeSetIV(set func([]byte), iv []byte) (raised any) {
	defer func() { raised = recover() }()
	set(iv)
	return
}

func TestGoLeanCBCEncrypterSetIV(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_CBC_ENCRYPTER_IV"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct{ Current, Input []byte }
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51001 {
		t.Fatalf("got %d profiles, want 51001", len(rows))
	}
	block, err := New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows {
		initial := [16]byte(row.Current)
		encrypter := NewCBCEncrypter(block, initial)
		decrypter := NewCBCDecrypter(block, initial)
		checkSetIV(t, i, "encrypter", encrypter.SetIV, encrypter.iv[:], row.Current, row.Input)
		checkSetIV(t, i, "decrypter", decrypter.SetIV, decrypter.iv[:], row.Current, row.Input)
		if encrypter.b != *block || decrypter.b != *block {
			t.Fatalf("row %d: underlying block changed", i)
		}
	}
}

func checkSetIV(t *testing.T, row int, mode string, set func([]byte), storage, initial, original []byte) {
	t.Helper()
	input := bytes.Clone(original)
	want := original
	var expectedPanic any
	if len(input) != 16 {
		expectedPanic, want = "cipher: incorrect length IV", initial
	}
	if got := invokeSetIV(set, input); got != expectedPanic ||
		!bytes.Equal(storage, want) || !bytes.Equal(input, original) {
		t.Fatalf("%s row %d: IV %x, panic %v, want %x / %v", mode, row, storage, got, want, expectedPanic)
	}
	if len(input) == 16 {
		input[0] ^= 0xff
		if !bytes.Equal(storage, want) {
			t.Fatalf("%s row %d: receiver retained input storage", mode, row)
		}
	}
	set(storage)
	if !bytes.Equal(storage, want) {
		t.Fatalf("%s row %d: self-copy changed the IV", mode, row)
	}
}
