package sha1

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1BlockGeneric(t *testing.T) {
	path := os.Getenv("GOLEAN_SHA1_BLOCK_FIXTURE")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words [5]uint32
		Input []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51001 {
		t.Fatalf("got %d profiles, want 51001", len(rows))
	}
	results := make([][5]uint32, len(rows))
	for i, row := range rows {
		receiver := digest{h: row.Words, len: uint64(i), nx: i % BlockSize}
		receiver.x[0] = 0xfe
		original := receiver
		want := original
		full := len(row.Input) / BlockSize * BlockSize
		if full != 0 {
			block(&want, row.Input[:full])
		}
		input := bytes.Clone(row.Input)
		blockGeneric(&receiver, input)
		if receiver != want || !bytes.Equal(input, row.Input) {
			t.Fatalf("row %d input %x: receiver %+v, want %+v", i, row.Input, receiver, want)
		}
		results[i] = want.h
	}
	if results[0] != ([5]uint32{0xda39a3ee, 0x5e6b4b0d, 0x3255bfef, 0x95601890, 0xafd80709}) {
		t.Fatalf("padded empty message: %x", results[0])
	}
	out, err := os.Create(path + "-out")
	if err != nil {
		t.Fatal(err)
	}
	if err := gob.NewEncoder(out).Encode(results); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d generic compression profiles passed", len(rows))
}
