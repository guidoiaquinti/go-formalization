package md5

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanMD5BlockGeneric(t *testing.T) {
	path := os.Getenv("GOLEAN_MD5_BLOCK_FIXTURE")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words [4]uint32
		Input []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51001 {
		t.Fatalf("got %d profiles, want 51001", len(rows))
	}
	results := make([][4]uint32, len(rows))
	for i, row := range rows {
		receiver := digest{s: row.Words, len: uint64(i), nx: i % BlockSize}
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
		results[i] = want.s
	}
	if results[0] != ([4]uint32{0xd98c1dd4, 0x04b2008f, 0x980980e9, 0x7e42f8ec}) {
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
