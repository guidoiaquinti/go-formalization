package aes

import (
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanNewCBCEncrypter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_NEW_CBC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		IV  [16]byte
		Key []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51001 || rows[0].Key != nil {
		t.Fatalf("unexpected fixture: %d rows", len(rows))
	}
	checkCBCNilBlock(t, "encrypter", func() { NewCBCEncrypter(nil, rows[0].IV) })
	checkCBCNilBlock(t, "decrypter", func() { NewCBCDecrypter(nil, rows[0].IV) })
	for i, row := range rows[1:] {
		block, err := New(row.Key)
		if err != nil {
			t.Fatal(err)
		}
		initialBlock, initialIV := *block, row.IV
		encrypter := NewCBCEncrypter(block, row.IV)
		decrypter := NewCBCDecrypter(block, row.IV)
		if *block != initialBlock {
			t.Fatalf("row %d: source block changed during construction", i+1)
		}
		*block = Block{}
		row.IV[0] ^= 0xff
		if encrypter.b != initialBlock || encrypter.iv != initialIV ||
			decrypter.b != initialBlock || decrypter.iv != initialIV {
			t.Fatalf("row %d: constructed state did not preserve the snapshot", i+1)
		}
	}
}

func checkCBCNilBlock(t *testing.T, mode string, construct func()) {
	t.Helper()
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Errorf("%s: nil block did not panic", mode)
		}
	}()
	construct()
}
