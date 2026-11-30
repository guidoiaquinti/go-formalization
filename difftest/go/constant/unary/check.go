package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Tag, ImagTag, Bits int
	N                      string
	D, I, ID               int64
	Want                   string
}

func integer(n *big.Int) string {
	if n.IsInt64() {
		return "small:" + n.String()
	}
	return "large:" + n.String()
}

func component(tag int, n *big.Int, d int64, negate bool) string {
	x := new(big.Int).Set(n)
	if negate {
		x.Neg(x)
	}
	switch tag {
	case 0:
		return "unknown"
	case 1:
		return fmt.Sprintf("bool:%t", x.Sign() != 0)
	case 3:
		return integer(x)
	case 4:
		return "rat:" + new(big.Rat).SetFrac(x, big.NewInt(d)).String()
	case 5:
		return "float:" + new(big.Rat).SetFrac(x, big.NewInt(d)).String()
	case 6:
		if negate {
			return "unknown"
		}
		if x.Sign() < 0 {
			return "-inf"
		}
		return "inf"
	default:
		return "text"
	}
}

func oracle(c fixture) string {
	n, ok := new(big.Int).SetString(c.N, 10)
	if !ok {
		log.Fatalf("bad fixture integer %q", c.N)
	}
	switch {
	case c.Op == 4:
		return "panic"
	case c.Tag == 0:
		return "unknown"
	case c.Op == 3 && c.Tag == 1:
		return fmt.Sprintf("bool:%t", n.Sign() == 0)
	case c.Op == 2 && c.Tag == 3:
		x := new(big.Int).Neg(n)
		x.Sub(x, big.NewInt(1))
		if c.Bits != 0 {
			mod := new(big.Int).Lsh(big.NewInt(1), uint(c.Bits))
			x.Mod(x, mod)
		}
		return integer(x)
	case c.Op < 2 && c.Tag >= 3:
		if c.Tag != 7 {
			return component(c.Tag, n, c.D, c.Op == 1)
		}
		im := component(c.ImagTag, big.NewInt(c.I), c.ID, c.Op == 1)
		if c.Op == 1 && im == "unknown" {
			return "unknown"
		}
		return "complex:" + component(4, n, c.D, c.Op == 1) + ";" + im
	default:
		return "panic"
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-unary-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprintln(&input, c.Op, c.Tag, c.N, c.D, c.ImagTag, c.I, c.ID, c.Bits)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-unary", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d unary rows\n", label, len(rows))
	}
	var fixed []fixture
	for op := range 5 {
		for tag := range 8 {
			for _, n := range []string{"0", "1", "-3", "-9223372036854775808", "9223372036854775808"} {
				for _, v := range []int{0, 1, 63, 64, 65, 145} {
					for im := 3; im <= 6; im++ {
						d := int64(1)
						if tag >= 4 {
							d = 4
						}
						fixed = append(fixed, fixture{op, tag, im, v, n, d, -3, 2, ""})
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
				tag := r.Intn(8)
				n := big.NewInt(int64(r.Uint64()))
				if tag == 3 {
					n.Lsh(n, uint(r.Intn(4)*32))
				}
				rows[i] = fixture{r.Intn(5), tag, 3 + r.Intn(4), r.Intn(180), n.String(),
					1 << r.Intn(24), int64(r.Uint64()), 1 << r.Intn(24), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_UNARY", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantUnary", "difftest/go/constant/unary/testdata/unary_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
