package ecdh

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func compare(a, b []byte) (less bool, raised any) {
	defer func() { raised = recover() }()
	return isLess(a, b), nil
}

func TestGoLeanIsLess(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FIPS_ECDH_IS_LESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []struct{ A, B []byte }
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 56476 {
		t.Fatalf("unexpected case count: %d", len(cases))
	}
	for i, p := range cases {
		a, b := bytes.Clone(p.A), bytes.Clone(p.B)
		got, raised := compare(a, b)
		var wantPanic any
		switch {
		case len(p.A) != len(p.B):
			wantPanic = "crypto/ecdh: internal error: mismatched isLess inputs"
		case len(p.A) > 72:
			wantPanic = "crypto/ecdh: internal error: isLess input too large"
		}
		if raised != wantPanic || (wantPanic == nil && got != (bytes.Compare(p.A, p.B) < 0)) ||
			!bytes.Equal(a, p.A) || !bytes.Equal(b, p.B) {
			t.Fatalf("row %d: isLess(%x, %x) = %t, panic %v, want panic %v and unchanged inputs", i, p.A, p.B, got, raised, wantPanic)
		}
	}
}
