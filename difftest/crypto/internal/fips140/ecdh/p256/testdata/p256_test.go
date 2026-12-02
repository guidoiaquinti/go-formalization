package ecdh

import (
	"bytes"
	"crypto/internal/fips140/nistec"
	"encoding/hex"
	"reflect"
	"testing"
)

func TestGoLeanP256(t *testing.T) {
	checkCurve(t, P224, nistec.NewP224Point, "P-224", p224Order,
		"ffffffffffffffffffffffffffff16a2e0b8f03e13dd29455c5c2a3d")
	checkCurve(t, P256, nistec.NewP256Point, "P-256", p256Order,
		"ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551")
	checkCurve(t, P384, nistec.NewP384Point, "P-384", p384Order,
		"ffffffffffffffffffffffffffffffffffffffffffffffffc7634d81f4372ddf581a0db248b0a77aecec196accc52973")
	checkCurve(t, P521, nistec.NewP521Point, "P-521", p521Order,
		"01fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa51868783bf2f966b7fcc0148f709a5d03bb5c9b8899c47aebb6fb71e91386409")
}

func checkCurve[P Point[P]](t *testing.T, construct func() *Curve[P], newPoint func() P, name curveID, storage []byte, expected string) {
	t.Helper()
	order, err := hex.DecodeString(expected)
	if err != nil {
		t.Fatal(err)
	}
	first := construct()
	for profile := range 2 {
		second := construct()
		if first == nil || second == nil || first == second {
			t.Fatal("expected a fresh curve")
		}
		if second.curve != name || !bytes.Equal(second.N, order) ||
			cap(second.N) != cap(storage) {
			t.Fatal("unexpected curve identifier or order descriptor")
		}
		if &second.N[0] != &first.N[0] || &second.N[0] != &storage[0] {
			t.Fatal("order did not share package storage")
		}
		if reflect.ValueOf(second.newPoint).Pointer() != reflect.ValueOf(newPoint).Pointer() {
			t.Fatal("wrong point constructor")
		}
		if point := second.newPoint(); point == nil || !bytes.Equal(point.Bytes(), []byte{0}) {
			t.Fatal("point constructor did not produce the point at infinity")
		}
		if profile == 0 {
			original := first.N[0]
			defer func() { first.N[0] = original }()
			first.N[0] = 0x5a
			order[0] = 0x5a
		}
	}
}
