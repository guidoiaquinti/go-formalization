package ecdsa

import (
	"bytes"
	"crypto/elliptic"
	fips "crypto/internal/fips140/ecdsa"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"testing"
	"testing/cryptotest"
)

type goLeanErrorReader struct {
	err error
}

func (r goLeanErrorReader) Read([]byte) (int, error) { return 0, r.err }

func goLeanGenerateFIPS(curve elliptic.Curve, reader io.Reader) (*PrivateKey, error) {
	switch curve {
	case elliptic.P224():
		return generateFIPS(curve, fips.P224(), reader)
	case elliptic.P256():
		return generateFIPS(curve, fips.P256(), reader)
	case elliptic.P384():
		return generateFIPS(curve, fips.P384(), reader)
	case elliptic.P521():
		return generateFIPS(curve, fips.P521(), reader)
	default:
		panic("unexpected fixture curve")
	}
}

func TestGoLeanECDSAGenerateFIPS(t *testing.T) {
	sentinel := errors.New("fixture reader failure")
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		for _, fixture := range []struct {
			reader io.Reader
			err    error
		}{
			{goLeanErrorReader{sentinel}, sentinel},
			{bytes.NewReader([]byte{1}), io.ErrUnexpectedEOF},
		} {
			key, err := goLeanGenerateFIPS(curve, fixture.reader)
			if key != nil || err != fixture.err {
				t.Fatalf("P%d: key=%v err=%v, want nil and original error %v", params.BitSize, key, err, fixture.err)
			}
		}
		for _, seed := range []uint64{17, 103, 2027} {
			t.Run(fmt.Sprintf("P%d/%d", params.BitSize, seed), func(t *testing.T) {
				cryptotest.SetGlobalRandom(t, seed)
				for i := range 4200 {
					key, err := goLeanGenerateFIPS(curve, rand.Reader)
					if err != nil || key == nil || key.Curve != curve {
						t.Fatalf("case %d: key=%v err=%v, want original curve", i, key, err)
					}
					if key.D.Sign() <= 0 || key.D.Cmp(params.N) >= 0 {
						t.Fatalf("case %d: out-of-range scalar %x", i, key.D)
					}
					x, y := curve.ScalarBaseMult(key.D.Bytes())
					if key.X.Cmp(x) != 0 || key.Y.Cmp(y) != 0 {
						t.Fatalf("case %d: wrong public point for scalar %x", i, key.D)
					}
				}
			})
		}
	}
}
