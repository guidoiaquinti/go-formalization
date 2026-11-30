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
	N, D      string
	Want      string
}

func intOf(raw string) *big.Int {
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		log.Fatalf("invalid fixture integer %q", raw)
	}
	return n
}

// Quantize an integer onto the nearest 512-significant-bit integer grid.
func roundedInteger(n *big.Int) *big.Int {
	drop := n.BitLen() - 512
	if drop <= 0 {
		return new(big.Int).Set(n)
	}
	magnitude := new(big.Int).Abs(n)
	quantum := new(big.Int).Lsh(big.NewInt(1), uint(drop))
	q, remainder := new(big.Int), new(big.Int)
	q.QuoRem(magnitude, quantum, remainder)
	tie := remainder.Lsh(remainder, 1).Cmp(quantum)
	if tie > 0 || tie == 0 && q.Bit(0) == 1 {
		q.Add(q, big.NewInt(1))
	}
	q.Lsh(q, uint(drop))
	if n.Sign() < 0 {
		q.Neg(q)
	}
	return q
}

func expected(c fixture) string {
	switch c.Mode {
	case 2, 4:
		return "unknown"
	case 5:
		return "panic:true not numeric"
	}
	switch c.Tag {
	case 0:
		return "rat:" + c.N + "/1:false"
	case 1:
		n := intOf(c.N)
		if n.BitLen() < 4096 {
			return "rat:" + c.N + "/1:false"
		}
		return fmt.Sprintf("float:%s/1:512:false:false", roundedInteger(n))
	case 2:
		return "rat:" + c.N + "/" + c.D + ":true"
	case 3:
		return "float:" + c.N + "/" + c.D + ":79:true:false"
	case 4:
		return "float:0/1:79:true:true"
	case 5:
		if intOf(c.N).Sign() < 0 {
			return "float:-Inf:79:true:false"
		}
		return "float:+Inf:79:true:false"
	default:
		return "unknown"
	}
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-to-float-*.gob")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = expected(*c)
			must(enc.Encode(*c))
			fmt.Fprintln(&input, c.Tag, c.Mode, c.N, c.D)
		}
		for i, got := range check.LeanRows("godiff-go-constant-to-float", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean got %q, want %q", label, i, got, rows[i].Want)
			}
		}
		fmt.Printf("%s: %d ToFloat inputs agree with Lean\n", label, len(rows))
	}
	var boundaries []fixture
	for mode := range 6 {
		for _, word := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			boundaries = append(boundaries, fixture{0, mode, fmt.Sprint(word), "1", ""})
		}
		for tag := 2; tag <= 8; tag++ {
			for _, n := range []string{"-1", "1"} {
				boundaries = append(boundaries, fixture{tag, mode, n, "2", ""})
			}
		}
		for _, bits := range []int{64, 4095, 4096, 4097, 4140} {
			top := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
			half := new(big.Int).Lsh(big.NewInt(1), uint(max(0, bits-513)))
			for adjustment := range 6 {
				n := new(big.Int).Mul(half, big.NewInt(int64(adjustment)))
				n.Add(n, top)
				for _, sign := range []int64{-1, 1} {
					boundaries = append(boundaries, fixture{1, mode, new(big.Int).Mul(n, big.NewInt(sign)).String(), "1", ""})
				}
			}
		}
	}
	// The retained last bit is odd at the final grid point below 2^4096.
	// Its midpoint rounds up to 2^4096, carrying into a new exponent.
	limit := new(big.Int).Lsh(big.NewInt(1), 4096)
	half := new(big.Int).Lsh(big.NewInt(1), 4096-513)
	midpoint := new(big.Int).Sub(limit, half)
	for mode := range 6 {
		for _, delta := range []int64{-1, 0, 1} {
			for _, sign := range []int64{-1, 1} {
				n := new(big.Int).Add(midpoint, big.NewInt(delta))
				n.Mul(n, big.NewInt(sign))
				boundaries = append(boundaries, fixture{1, mode, n.String(), "1", ""})
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				tag := rng.Intn(9)
				mode := rng.Intn(6)
				n := big.NewInt(int64(rng.Uint64()))
				d := big.NewInt(1)
				if tag == 1 {
					if i%3 == 0 {
						n.Lsh(n, uint(4000+rng.Intn(100)))
						n.Add(n, new(big.Int).SetUint64(rng.Uint64()))
					} else {
						n.Lsh(n, 64)
					}
				} else if tag == 2 || tag == 3 {
					d.Lsh(d, uint(rng.Intn(32)))
					r := new(big.Rat).SetFrac(n, d)
					n, d = r.Num(), r.Denom()
				}
				rows[i] = fixture{tag, mode, n.String(), d.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_TO_FLOAT", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanToFloat", "difftest/go/constant/to-float/testdata/float_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
