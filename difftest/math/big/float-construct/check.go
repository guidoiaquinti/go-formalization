package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Precision, Mode, Accuracy int
	Negative                        bool
	Value                           string
	Word, Binary, Requested         uint64
	Raw                             []byte
	Want                            string
}

type state struct {
	Kind, Mode, Accuracy int
	Precision            uint64
	Negative             bool
	Magnitude            *big.Rat
}

func (s state) wire() string {
	value := "0"
	if s.Kind == 1 {
		value = s.Magnitude.String()
	}
	if s.Kind == 2 {
		value = "inf"
	}
	return fmt.Sprintf("%s:%t:%d:%d:%d", value, s.Negative, s.Precision, s.Mode, s.Accuracy)
}

func power(exp int) *big.Rat {
	n, d := big.NewInt(1), big.NewInt(1)
	if exp >= 0 {
		n.Lsh(n, uint(exp))
	} else {
		d.Lsh(d, uint(-exp))
	}
	return new(big.Rat).SetFrac(n, d)
}

func (s state) rounded() state {
	if s.Kind != 1 {
		return s
	}
	r := s.Magnitude
	n, d := r.Num(), r.Denom()
	exp := n.BitLen() - d.BitLen()
	if r.Cmp(power(exp)) < 0 {
		exp--
	}
	if s.Precision > uint64(n.BitLen()) {
		return s
	}
	step := power(exp + 1 - int(s.Precision))
	k := new(big.Rat).Quo(r, step)
	if k.IsInt() {
		return s
	}
	lo := new(big.Int).Quo(k.Num(), k.Denom())
	lower := new(big.Rat).Mul(new(big.Rat).SetInt(lo), step)
	upper := new(big.Rat).Add(lower, step)
	near := new(big.Rat).Sub(r, lower).Cmp(new(big.Rat).Sub(upper, r))
	up := [6]bool{near > 0 || near == 0 && lo.Bit(0) == 1, near >= 0, false, true, s.Negative, !s.Negative}[s.Mode]
	s.Accuracy = -1
	if up != s.Negative {
		s.Accuracy = 1
	}
	s.Magnitude = lower
	if up {
		s.Magnitude = upper
	}
	return s
}

func (s state) set(kind int, neg bool, value *big.Rat, defaultPrec uint64) state {
	if s.Precision == 0 {
		s.Precision = defaultPrec
	}
	s.Kind, s.Negative, s.Magnitude, s.Accuracy = kind, neg, value, 0
	return s.rounded()
}

func (s state) integer(v *big.Int, sign bool, defaultPrec uint64) state {
	if v.Sign() == 0 {
		return s.set(0, sign, nil, defaultPrec)
	}
	abs := new(big.Int).Abs(v)
	return s.set(1, sign, new(big.Rat).SetInt(abs), defaultPrec)
}

func (s state) binary(word uint64, fresh bool) string {
	v := math.Float64frombits(word)
	if math.IsNaN(v) {
		if fresh {
			return "panic:NewFloat(NaN)"
		}
		if s.Precision == 0 {
			s.Precision = 53
		}
		return "panic:Float.SetFloat64(NaN):" + s.wire()
	}
	sign := math.Signbit(v)
	if v == 0 {
		return s.set(0, sign, nil, 53).wire()
	}
	if math.IsInf(v, 0) {
		return s.set(2, sign, nil, 53).wire()
	}
	fraction := new(big.Rat).SetFloat64(math.Abs(v))
	return s.set(1, sign, fraction, 53).wire()
}

func oracle(c fixture) string {
	z := state{c.Kind, c.Mode, c.Accuracy, uint64(c.Precision), c.Negative, big.NewRat(13, 8)}
	u := new(big.Int).SetUint64(c.Word)
	i := big.NewInt(int64(c.Word))
	n, ok := new(big.Int).SetString(c.Value, 10)
	if !ok {
		log.Fatal("invalid test integer", c.Value)
	}
	p := z
	p.Precision, p.Accuracy = min(c.Requested, math.MaxUint32), 0
	if c.Requested == 0 && p.Kind == 1 {
		p.Kind, p.Accuracy = 0, -1
		if p.Negative {
			p.Accuracy = 1
		}
	} else if c.Requested != 0 {
		p = p.rounded()
	}
	raw := make([]string, len(c.Raw))
	for j, b := range c.Raw {
		raw[j] = strconv.Itoa(int(b))
	}
	return strings.Join([]string{
		z.integer(u, c.Negative, 64).wire(), z.integer(u, false, 64).wire(), z.integer(i, i.Sign() < 0, 64).wire(),
		z.integer(n, n.Sign() < 0, uint64(max(n.BitLen(), 64))).wire(), p.wire(), z.binary(c.Binary, false),
		(state{}).binary(c.Binary, true), strings.Join(raw, ","),
	}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-big-float-construct-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			sign := 0
			if c.Negative {
				sign = 1
			}
			fmt.Fprint(&input, c.Kind, " ", sign, " ", c.Precision, " ", c.Mode, " ", c.Accuracy,
				" ", c.Value, " ", c.Word, " ", c.Binary, " ", c.Requested)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-construct", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: got %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float construction rows\n", label, len(rows))
	}
	binary := []uint64{0, 1 << 63, 1, (1 << 52) - 1, 1 << 52, 0x3ff8000000000000,
		0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0xfff8000000000000, 0x7fefffffffffffff}
	requests := []uint64{0, 1, 2, 3, 4, 53, 64, math.MaxUint32}
	if strconv.IntSize == 64 {
		requests = append(requests, math.MaxUint32+1, math.MaxUint64)
	}
	var fixed []fixture
	for kind := range 3 {
		for mode := range 6 {
			for j, word := range binary {
				for _, request := range requests {
					prec := []int{0, 4, 53, 65}[j%4]
					if kind == 1 && prec == 0 {
						prec = 4
					}
					fixed = append(fixed, fixture{kind, prec, mode, 1, j%2 == 0, "-18446744073709551617",
						[]uint64{0, 1 << 63, ^uint64(0), 13}[j%4], word, request, []byte{0, 255, 'x'}, ""})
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
				kind, prec := r.Intn(3), r.Intn(101)
				if i%5 == 0 {
					prec = 0
				}
				if kind == 1 {
					prec = max(4, prec)
				}
				value := big.NewInt(int64(r.Uint64()))
				value.Lsh(value, uint(r.Intn(145)))
				raw := make([]byte, r.Intn(11))
				r.Read(raw)
				rows[i] = fixture{kind, prec, r.Intn(6), r.Intn(3) - 1, r.Intn(2) == 1, value.String(),
					r.Uint64(), r.Uint64(), requests[r.Intn(len(requests))], raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_CONSTRUCT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatConstruct", "difftest/math/big/float-construct/testdata/construct_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
