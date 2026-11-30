package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag, Mode int
	N         string
	Extra     int
	Want      string
}

func formatInteger(n *big.Int, retained bool) string {
	if n.IsInt64() {
		return "small:" + n.String()
	}
	return fmt.Sprintf("wide:%s:%t", n, retained)
}

// A dyadic is integral exactly when its lowest nonzero bit remains at bit zero
// or above after shifting. This oracle needs no big.Float conversion.
func exactDyadic(magnitude *big.Int, shift int) (*big.Int, bool) {
	if magnitude.Sign() == 0 {
		return new(big.Int), true
	}
	if shift >= 0 {
		return new(big.Int).Lsh(magnitude, uint(shift)), true
	}
	drop := uint(-shift)
	if magnitude.TrailingZeroBits() < drop {
		return nil, false
	}
	return new(big.Int).Rsh(magnitude, drop), true
}

func expectedFloatInteger(n *big.Int, shift int) string {
	if n.Sign() == 0 {
		return "small:0"
	}
	exponent := n.BitLen() + shift
	if exponent <= -4096 || exponent >= 4096 {
		return "unknown"
	}
	sign := n.Sign()
	magnitude := new(big.Int).Abs(n)
	if exact, ok := exactDyadic(magnitude, shift); ok {
		return formatInteger(exact.Mul(exact, big.NewInt(int64(sign))), false)
	}
	drop := magnitude.BitLen() - 508
	if drop <= 0 {
		return "unknown"
	}
	down := new(big.Int).Rsh(magnitude, uint(drop))
	up := new(big.Int).Set(down)
	if magnitude.TrailingZeroBits() < uint(drop) {
		up.Add(up, big.NewInt(1))
	}
	for _, rounded := range []*big.Int{down, up} {
		if exact, ok := exactDyadic(rounded, shift+drop); ok {
			return formatInteger(exact.Mul(exact, big.NewInt(int64(sign))), false)
		}
	}
	return "unknown"
}

func expected(c fixture) string {
	switch c.Mode {
	case 2, 4:
		return "unknown"
	case 5:
		return "panic:true not numeric"
	}
	n, ok := new(big.Int).SetString(c.N, 10)
	if !ok {
		log.Fatalf("invalid fixture integer %q", c.N)
	}
	switch c.Tag {
	case 0:
		return "small:" + c.N
	case 1:
		if c.Mode == 0 {
			return "wide:" + c.N + ":true"
		}
		if n.BitLen() >= 4096 {
			return "unknown"
		}
		return formatInteger(n, false)
	case 2:
		rat := new(big.Rat).SetFrac(n, big.NewInt(int64(c.Extra)))
		if rat.IsInt() {
			return formatInteger(rat.Num(), true)
		}
	case 3:
		return expectedFloatInteger(n, c.Extra)
	case 4:
		return "small:0"
	}
	return "unknown"
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-to-int-*.gob")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = expected(*c)
			must(enc.Encode(*c))
			fmt.Fprintln(&input, c.Tag, c.Mode, c.N, c.Extra)
		}
		for i, got := range check.LeanRows("godiff-go-constant-to-int", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean got %q, want %q", label, i, got, rows[i].Want)
			}
		}
		fmt.Printf("%s: %d ToInt inputs agree with Lean\n", label, len(rows))
	}
	var boundaries []fixture
	nearOne := new(big.Int).Lsh(big.NewInt(1), 509)
	for mode := range 6 {
		for _, word := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			boundaries = append(boundaries, fixture{0, mode, fmt.Sprint(word), 1, ""})
		}
		for _, n := range []string{"-9223372036854775809", "-1", "0", "1", "9223372036854775808"} {
			boundaries = append(boundaries, fixture{1, mode, n, 1, ""}, fixture{2, mode, n, 1, ""}, fixture{2, mode, n, 2, ""})
		}
		for _, width := range []int{4095, 4096, 4097} {
			wide := new(big.Int).Lsh(big.NewInt(1), uint(width-1))
			boundaries = append(boundaries, fixture{1, mode, wide.String(), 1, ""})
		}
		for _, power := range []int{-4098, -4097, -4096, -1, 0, 1, 62, 63, 1024, 4094, 4095, 4096} {
			boundaries = append(boundaries, fixture{3, mode, "1", power, ""}, fixture{3, mode, "-1", power, ""})
		}
		for delta := int64(-8); delta <= 8; delta++ {
			above := new(big.Int).Add(nearOne, big.NewInt(delta))
			boundaries = append(boundaries, fixture{3, mode, above.String(), -509, ""},
				fixture{3, mode, above.Neg(above).String(), -509, ""})
		}
		// Both directed rounding modes reach an integer. The toward-zero
		// result is observed because that pass runs first.
		largeMidpoint := new(big.Int).Add(nearOne, big.NewInt(1))
		boundaries = append(boundaries, fixture{3, mode, largeMidpoint.String(), -1, ""},
			fixture{3, mode, largeMidpoint.Neg(largeMidpoint).String(), -1, ""})
		for tag := 4; tag <= 8; tag++ {
			boundaries = append(boundaries, fixture{tag, mode, "1", 1, ""}, fixture{tag, mode, "-1", 1, ""})
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				tag, mode := rng.Intn(9), rng.Intn(6)
				n := big.NewInt(int64(rng.Uint64()))
				extra := 1
				switch tag {
				case 1:
					n.Lsh(n, uint(rng.Intn(4096)))
				case 2:
					extra += rng.Intn(16)
				case 3:
					extra = rng.Intn(8250) - 4125
					if i%2 == 0 {
						extra = -509
						n.Add(nearOne, big.NewInt(int64(rng.Intn(4096))-2048))
						if rng.Intn(2) == 0 {
							n.Neg(n)
						}
					}
				}
				rows[i] = fixture{tag, mode, n.String(), extra, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_TO_INT", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanToInt", "difftest/go/constant/to-int/testdata/int_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
