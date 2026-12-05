package ecdsa

import (
	"crypto/ecdh"
	"crypto/elliptic"
	"testing"
)

type curveWrapper struct{ elliptic.Curve }

type noncomparableCurve struct {
	elliptic.Curve
	data []byte
}

func TestGoLeanCurveToECDH(t *testing.T) {
	p256 := elliptic.P256()
	var nilWrapper *curveWrapper
	for i, profile := range []struct {
		input elliptic.Curve
		want  ecdh.Curve
	}{
		{p256, ecdh.P256()},
		{elliptic.P384(), ecdh.P384()},
		{elliptic.P521(), ecdh.P521()},
		{elliptic.P224(), nil},
		{nil, nil},
		{&curveWrapper{p256}, nil},
		{p256.Params(), nil},
		{nilWrapper, nil},
		{noncomparableCurve{p256, []byte{1}}, nil},
	} {
		if got := curveToECDH(profile.input); got != profile.want {
			t.Fatalf("profile %d input %T: got %v, want singleton %v", i, profile.input, got, profile.want)
		}
	}
}
