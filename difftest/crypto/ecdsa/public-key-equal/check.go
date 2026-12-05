package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type curveToken struct{ elliptic.Curve }

func main() {
	p256 := elliptic.P256()
	curves := []elliptic.Curve{nil, p256, elliptic.P384(), &curveToken{p256}, &curveToken{p256}}
	var wire bytes.Buffer
	var expected []string
	record := func(x, y, u, v *big.Int, curve, otherCurve, mode int) {
		a := &ecdsa.PublicKey{Curve: curves[curve], X: x, Y: y}
		var b crypto.PublicKey
		switch mode {
		case 0:
			b = struct{}{}
		case 1:
			b = &ecdsa.PublicKey{Curve: curves[otherCurve], X: u, Y: v}
		}
		want := mode == 1 && x.CmpAbs(u) == 0 && y.CmpAbs(v) == 0 && curve == otherCurve
		if got := a.Equal(b); got != want {
			log.Fatalf("coordinates %s %s / %s %s, curves %d/%d mode %d: Go %t, want %t",
				x, y, u, v, curve, otherCurve, mode, got, want)
		}
		fmt.Fprintln(&wire, x, y, curve, mode%2, u, v, otherCurve)
		expected = append(expected, strconv.FormatBool(want))
	}
	for i := range curves {
		for j := range curves {
			for mode := range 3 {
				record(big.NewInt(-1), big.NewInt(0), big.NewInt(1), big.NewInt(0), i, j, mode)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var raw [64]byte
			random.Read(raw[:])
			x, y := new(big.Int).SetBytes(raw[:32]), new(big.Int).SetBytes(raw[32:])
			if i%2 == 0 {
				x.Neg(x)
			}
			u, v := new(big.Int).Neg(x), new(big.Int).Neg(y)
			switch i % 4 {
			case 1:
				u.Xor(u, big.NewInt(1))
			case 2:
				v.Xor(v, big.NewInt(1))
			}
			curve := random.Intn(len(curves))
			otherCurve := curve
			if i%4 == 3 {
				otherCurve = random.Intn(len(curves))
			}
			record(x, y, u, v, curve, otherCurve, 1)
		}
	}
	for i, got := range check.LeanRows("godiff-ecdsa-public-key-equal", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDSA public-key equality profiles matched\n", len(expected))
}
