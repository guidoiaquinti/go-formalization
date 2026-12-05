package ecdsa_test

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"math/big"
	mathrand "math/rand/v2"
	"os"
	"testing"
	"testing/cryptotest"
)

type goLeanObservedCurve struct {
	elliptic.Curve
	params *elliptic.CurveParams
	calls  int
}

func (c *goLeanObservedCurve) Params() *elliptic.CurveParams { return c.params }

func (c *goLeanObservedCurve) ScalarBaseMult(scalar []byte) (*big.Int, *big.Int) {
	c.calls++
	return c.Curve.ScalarBaseMult(scalar)
}

func TestGoLeanECDSAGenerateKey(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_ECDSA_GENERATE_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	output := bufio.NewWriter(file)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		bits := params.BitSize
		for _, seed := range []uint64{17, 103, 2027} {
			t.Run(fmt.Sprintf("P%d/%d", bits, seed), func(t *testing.T) {
				cryptotest.SetGlobalRandom(t, seed)
				profiles := mathrand.New(mathrand.NewPCG(seed, uint64(bits)))
				copyParams := *params
				for i := range 4200 {
					observed := &goLeanObservedCurve{Curve: curve, params: params}
					wantRoute, wantCalls := bits, 0
					if profiles.IntN(2) == 0 {
						observed.params = &copyParams
						wantRoute, wantCalls = 0, 1
					}
					key, err := ecdsa.GenerateKey(observed, rand.Reader)
					if err != nil || key == nil || key.Curve != observed || observed.calls != wantCalls {
						t.Fatalf("case %d: key=%v err=%v curve calls=%d, want original curve and %d calls", i, key, err, observed.calls, wantCalls)
					}
					if key.D.Sign() <= 0 || key.D.Cmp(params.N) >= 0 {
						t.Fatalf("case %d: out-of-range scalar %x", i, key.D)
					}
					x, y := curve.ScalarBaseMult(key.D.Bytes())
					if key.X.Cmp(x) != 0 || key.Y.Cmp(y) != 0 {
						t.Fatalf("case %d: wrong public point for scalar %x", i, key.D)
					}
					if _, err := fmt.Fprintln(output, wantRoute); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
}
