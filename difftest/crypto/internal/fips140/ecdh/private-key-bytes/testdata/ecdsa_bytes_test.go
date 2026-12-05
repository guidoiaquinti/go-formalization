package ecdsa

import (
	"bytes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanKeyBytes(t *testing.T) {
	var private *PrivateKey
	var public *PublicKey
	checkNilReceiver(t, "private", private.Bytes)
	checkNilReceiver(t, "public", public.Bytes)
	if (&PrivateKey{}).Bytes() != nil || (&PublicKey{}).Bytes() != nil {
		t.Fatal("nil stored slice did not return nil")
	}
	f, err := os.Open(os.Getenv("GOLEAN_FIPS_ECDH_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []struct {
		Bytes  []byte
		Spare  int
		Offset int
	}
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 51016 {
		t.Fatalf("got %d slice profiles", len(cases))
	}
	for i, p := range cases {
		backing := make([]byte, p.Offset+len(p.Bytes)+p.Spare)
		stored := backing[p.Offset : p.Offset+len(p.Bytes)]
		copy(stored, p.Bytes)
		private := &PrivateKey{d: stored}
		checkSlice(t, "private", i, private.Bytes, private.d, p.Bytes)
		copy(stored, p.Bytes)
		clear(stored[len(stored):cap(stored)])
		public := &PublicKey{q: stored}
		checkSlice(t, "public", i, public.Bytes, public.q, p.Bytes)
	}
}

func checkNilReceiver(t *testing.T, name string, get func() []byte) {
	t.Helper()
	defer func() {
		if raised := recover(); raised == nil {
			t.Fatalf("%s: expected panic", name)
		} else if _, ok := raised.(runtime.Error); !ok {
			t.Fatalf("%s: unexpected panic: %v", name, raised)
		}
	}()
	_ = get()
}

func checkSlice(t *testing.T, name string, row int, get func() []byte, stored, expected []byte) {
	t.Helper()
	got := get()
	if got == nil || cap(got) != cap(stored) || !bytes.Equal(got, expected) {
		t.Fatalf("%s row %d: slice descriptor changed", name, row)
	}
	if cap(got) == 0 {
		return
	}
	gotStorage := got[:cap(got)]
	wantStorage := stored[:cap(stored)]
	if &gotStorage[0] != &wantStorage[0] {
		t.Fatalf("%s row %d: returned a different backing array or offset", name, row)
	}
	last := len(wantStorage) - 1
	changed := wantStorage[last] ^ 0xff
	gotStorage[last] = changed
	if wantStorage[last] != changed || get()[:cap(stored)][last] != changed {
		t.Fatalf("%s row %d: mutation not visible in stored slice and later read", name, row)
	}
}
