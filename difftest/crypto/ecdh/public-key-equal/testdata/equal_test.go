package ecdh

import (
	"bytes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func equalPanic(call func() bool) (raised any) {
	defer func() { raised = recover() }()
	_ = call()
	return nil
}

func TestGoLeanPublicKeyEqual(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ECDH_PUBLIC_EQUAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		LeftCurve, RightCurve int
		Left, Right           []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51018 {
		t.Fatalf("got %d rows, want 51018", len(rows))
	}
	var nilPublic *PublicKey
	var nilPrivate *PrivateKey
	if nilPublic.Equal(nil) || (&PublicKey{}).Equal(&PrivateKey{}) ||
		nilPrivate.Equal(nil) || (&PrivateKey{}).Equal(&PublicKey{}) {
		t.Fatal("wrong dynamic type was accepted")
	}
	for _, call := range []func() bool{
		func() bool { return nilPublic.Equal(&PublicKey{}) },
		func() bool { return (&PublicKey{}).Equal(nilPublic) },
		func() bool { return nilPrivate.Equal(&PrivateKey{}) },
		func() bool { return (&PrivateKey{}).Equal(nilPrivate) },
	} {
		if _, ok := equalPanic(call).(runtime.Error); !ok {
			t.Fatal("nil key pointer did not cause a runtime panic")
		}
	}
	var nilNist *nistCurve
	curves := []Curve{nil, P256(), P384(), P521(), X25519(), nilNist,
		&nistCurve{name: "P-256"}, &nistCurve{name: "P-256"}}
	for i, row := range rows {
		a := &PublicKey{curve: curves[row.LeftCurve], publicKey: row.Left}
		b := &PublicKey{curve: curves[row.RightCurve], publicKey: row.Right}
		want := row.LeftCurve == row.RightCurve && bytes.Equal(row.Left, row.Right)
		if got := a.Equal(b); got != want {
			t.Fatalf("row %d: Equal = %t, want %t", i, got, want)
		}
		left := &PrivateKey{curve: curves[row.LeftCurve], privateKey: row.Left}
		right := &PrivateKey{curve: curves[row.RightCurve], privateKey: row.Right}
		if got := left.Equal(right); got != want {
			t.Fatalf("row %d: private Equal = %t, want %t", i, got, want)
		}
	}
}
