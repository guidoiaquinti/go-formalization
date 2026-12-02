package ecdh

import (
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func nistStringPanic(c *nistCurve) (raised any) {
	defer func() { raised = recover() }()
	_ = c.String()
	return nil
}

func TestGoLeanNistCurveString(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ECDH_NIST_NAMES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var names []string
	if err := gob.NewDecoder(f).Decode(&names); err != nil {
		t.Fatal(err)
	}
	if len(names) != 51260 {
		t.Fatalf("got %d names, want 51260", len(names))
	}
	if raised := nistStringPanic(nil); raised == nil {
		t.Fatal("nil receiver did not panic")
	} else if _, ok := raised.(runtime.Error); !ok {
		t.Fatalf("nil receiver panic was %T, want runtime.Error", raised)
	}
	for _, profile := range []struct {
		name   string
		call   func() Curve
		stored *nistCurve
		others [2]Curve
	}{
		{"P256", P256, p256, [2]Curve{P384(), P521()}},
		{"P384", P384, p384, [2]Curve{P256(), P521()}},
		{"P521", P521, p521, [2]Curve{P256(), P384()}},
	} {
		first, second := profile.call(), profile.call()
		if profile.stored == nil || first != profile.stored || second != first ||
			first == profile.others[0] || first == profile.others[1] {
			t.Fatalf("%s calls returned %p and %p, want the distinct package singleton %p", profile.name, first, second, profile.stored)
		}
	}
	for _, profile := range []struct {
		curve Curve
		name  string
	}{
		{P256(), "P-256"},
		{P384(), "P-384"},
		{P521(), "P-521"},
	} {
		curve, ok := profile.curve.(*nistCurve)
		if !ok || curve == nil || curve.String() != profile.name {
			t.Fatalf("public curve %T: want %q", profile.curve, profile.name)
		}
	}
	for i, name := range names {
		curve := nistCurve{name: name}
		if got := curve.String(); got != name {
			t.Fatalf("row %d: got %q, want %q", i, got, name)
		}
	}
}
