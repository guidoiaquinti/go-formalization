package ecdh

import (
	"bytes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func keyBytesPanic(method func() []byte) (raised any) {
	defer func() { raised = recover() }()
	_ = method()
	return nil
}

func TestGoLeanPublicKeyBytes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ECDH_PUBLIC_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var encodings [][]byte
	if err := gob.NewDecoder(f).Decode(&encodings); err != nil {
		t.Fatal(err)
	}
	if len(encodings) != 51014 {
		t.Fatalf("got %d encodings, want 51014", len(encodings))
	}
	var public *PublicKey
	var private *PrivateKey
	checkNilKeyBytes(t, "public", public.Bytes)
	checkNilKeyBytes(t, "private", private.Bytes)
	// Gob collapses empty slices to nil.
	encodings[1] = []byte{}
	for i, encoding := range encodings {
		pub := &PublicKey{publicKey: bytes.Clone(encoding)}
		priv := &PrivateKey{privateKey: bytes.Clone(encoding)}
		checkKeyBytesCopy(t, "public", i, pub.Bytes, pub.publicKey, encoding)
		checkKeyBytesCopy(t, "private", i, priv.Bytes, priv.privateKey, encoding)
	}
}

func checkNilKeyBytes(t *testing.T, name string, method func() []byte) {
	t.Helper()
	if raised := keyBytesPanic(method); raised == nil {
		t.Fatalf("nil %s receiver did not panic", name)
	} else if _, ok := raised.(runtime.Error); !ok {
		t.Fatalf("nil %s receiver panic was %T, want runtime.Error", name, raised)
	}
}

func checkKeyBytesCopy(t *testing.T, name string, row int, method func() []byte, stored, encoding []byte) {
	t.Helper()
	first, second := method(), method()
	if first == nil || second == nil || !bytes.Equal(first, encoding) || !bytes.Equal(second, encoding) {
		t.Fatalf("%s row %d: unexpected copy of %x", name, row, encoding)
	}
	if len(first) == 0 {
		return
	}
	first[0] ^= 0xff
	if !bytes.Equal(second, encoding) || !bytes.Equal(stored, encoding) {
		t.Fatalf("%s row %d: mutating one copy changed the stored encoding or the other copy", name, row)
	}
	stored[0] ^= 0xff
	if !bytes.Equal(second, encoding) {
		t.Fatalf("%s row %d: mutating the stored encoding changed the returned copy", name, row)
	}
}
