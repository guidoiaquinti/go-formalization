package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y       string
	Mode, Z, R int
	Want       string
}

func fromDecimal(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return n
}

func sameOutput(c fixture) bool { return c.Z != 0 && c.Z != 1 && c.Z == c.R }

func oracle(c fixture) string {
	x, y := fromDecimal(c.X), fromDecimal(c.Y)
	if y.Sign() == 0 {
		return "panic:division by zero"
	}
	ratio := new(big.Rat).SetFrac(x, y)
	z := new(big.Int).Quo(ratio.Num(), ratio.Denom())
	originalQ := new(big.Int).Set(z)
	reusedDivisor := c.R == 3 && c.Z != 3
	if !ratio.IsInt() {
		zRat := new(big.Rat).SetInt(z)
		switch c.Mode {
		case 0:
			step := big.NewInt(int64(ratio.Sign()))
			other := new(big.Int).Add(z, step)
			otherRat := new(big.Rat).SetInt(other)
			toZ := new(big.Rat).Sub(ratio, zRat)
			toOther := new(big.Rat).Sub(otherRat, ratio)
			difference := toZ.Abs(toZ).Cmp(toOther.Abs(toOther))
			if reusedDivisor || difference > 0 || difference == 0 && z.Bit(0) != 0 {
				z = other
			}
		case 2:
		case 4:
			if ratio.Sign() < 0 {
				z.Sub(z, big.NewInt(1))
			}
		case 5:
			if ratio.Sign() > 0 {
				z.Add(z, big.NewInt(1))
			}
		default:
			return "panic:unsupported rounding mode"
		}
	}
	r := new(big.Int).Sub(x, new(big.Int).Mul(y, z))
	if reusedDivisor && z.Cmp(originalQ) != 0 {
		r.SetInt64(0)
	}
	outQ, outR := z.String(), r.String()
	if sameOutput(c) {
		outQ = outR
	}
	if c.Z == 0 {
		outQ = "nil"
	}
	if c.R == 0 {
		outR = "nil"
	}
	return outQ + ":" + outR
}

func main() {
	f, err := os.CreateTemp("", "golean-int-divide-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			same := 0
			if sameOutput(*c) {
				same = 1
			}
			quotientCap := 0
			switch c.Z {
			case 1, 4:
				quotientCap = 1
			case 2:
				quotientCap = cap(fromDecimal(c.X).Bits())
			case 3:
				quotientCap = cap(fromDecimal(c.Y).Bits())
			}
			fmt.Fprintln(&input, c.X, c.Y, c.Mode, c.Z, c.R, same, strconv.IntSize, quotientCap, cap(fromDecimal(c.Y).Bits()))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-divide", len(rows), strings.NewReader(input.String())) {
			if !sameOutput(rows[i]) && (rows[i].R != 3 || fromDecimal(rows[i].Y).BitLen() <= strconv.IntSize) && got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d integer division rows\n", label, len(rows))
	}
	values := []string{"0", "1", "-1", "-5", "5", "7", "-7", "9007199254740993", "-9223372036854775808"}
	for _, b := range []uint{63, 64, 65, 127, 128, 971, 1024, 1040} {
		n := new(big.Int).Lsh(big.NewInt(1), b)
		values = append(values, n.String(), new(big.Int).Sub(n, big.NewInt(1)).String())
	}
	var fixed []fixture
	for _, x := range values {
		for _, y := range []string{"0", "1", "2", "-2", "-3", "3", "18446744073709551617", "-18446744073709551617", "36893488147419103235"} {
			for mode := range 7 {
				for z := range 5 {
					for r := range 5 {
						fixed = append(fixed, fixture{x, y, mode, z, r, ""})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x := big.NewInt(int64(r.Uint64()))
				y := big.NewInt(int64(r.Uint64()))
				if i%4 == 0 {
					x.Lsh(x, uint(r.Intn(1100)))
				}
				if i%9 == 0 {
					y.SetInt64(int64(r.Intn(17) - 8))
				}
				mode, z, rem := r.Intn(7), r.Intn(5), r.Intn(5)
				if i%7 == 0 {
					y.Lsh(y, uint(1+r.Intn(256)))
					y.Add(y, big.NewInt(int64(r.Intn(32768))))
				}
				rows[i] = fixture{x.String(), y.String(), mode, z, rem, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_DIVIDE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntDivide", "difftest/math/big/int-divide/testdata/divide_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
