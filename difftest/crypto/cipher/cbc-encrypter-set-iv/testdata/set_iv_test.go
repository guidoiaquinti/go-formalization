package cipher

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func invokeSetIV(set func(*cbc, []byte), receiver *cbc, input []byte) (panicValue any) {
	defer func() { panicValue = recover() }()
	set(receiver, input)
	return
}

func TestGoLeanCBCEncrypterSetIV(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CBC_ENCRYPTER_IV"))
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
	for _, mode := range []struct {
		name string
		set  func(*cbc, []byte)
	}{
		{"encrypter", func(receiver *cbc, input []byte) { (*cbcEncrypter)(receiver).SetIV(input) }},
		{"decrypter", func(receiver *cbc, input []byte) { (*cbcDecrypter)(receiver).SetIV(input) }},
	} {
		t.Run(mode.name, func(t *testing.T) { checkSetIVProfiles(t, mode.set, rows) })
	}
}

func checkSetIVProfiles(t *testing.T, set func(*cbc, []byte), rows []struct{ Current, Input []byte }) {
	t.Helper()
	for i, row := range rows {
		storage, input := bytes.Clone(row.Current), bytes.Clone(row.Input)
		receiver := cbc{iv: storage, blockSize: len(storage) + 1, tmp: []byte{0xa5}}
		want := row.Input
		var expectedPanic any
		if len(row.Current) != len(row.Input) {
			expectedPanic, want = "cipher: incorrect length IV", row.Current
		}
		got := invokeSetIV(set, &receiver, input)
		if got != expectedPanic || !bytes.Equal(storage, want) ||
			!bytes.Equal(receiver.iv, want) || !bytes.Equal(input, row.Input) ||
			receiver.blockSize != len(storage)+1 || !bytes.Equal(receiver.tmp, []byte{0xa5}) || receiver.b != nil {
			t.Fatalf("row %d: panic %v, state %+v, storage %x, want panic %v and IV %x", i, got, receiver, storage, expectedPanic, want)
		}
		if len(storage) != 0 && &receiver.iv[0] != &storage[0] {
			t.Fatalf("row %d: IV storage replaced", i)
		}
	}
	for _, offsets := range [][2]int{{0, 1}, {1, 0}, {0, 0}} {
		data := []byte{1, 2, 3, 4}
		destination := data[offsets[0]:][:3]
		source := data[offsets[1]:][:3]
		want := bytes.Clone(source)
		receiver := cbc{iv: destination}
		set(&receiver, source)
		if !bytes.Equal(destination, want) {
			t.Fatalf("overlap %v: IV %x, want %x", offsets, destination, want)
		}
	}
}
