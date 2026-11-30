package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Sign, Exp, InputPrec, Mode, OutPrec int
	Sig                                       uint64
	Prefix                                    []byte
	Want                                      string
}

func wire(text []byte) string {
	cells := make([]string, len(text))
	for i, b := range text {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func digitCount(c fixture) int {
	if c.OutPrec >= 0 {
		return c.OutPrec
	}
	return (bits.Len64(c.Sig) - 1 - bits.TrailingZeros64(c.Sig) + 3) / 4
}

func binaryHex(c fixture) string {
	digits := digitCount(c)
	width := 1 + 4*digits
	exp := c.Exp + bits.Len64(c.Sig) - 1
	n := new(big.Int).SetUint64(c.Sig)
	if lost := bits.Len64(c.Sig) - width; lost > 0 {
		factor := new(big.Int).Lsh(big.NewInt(1), uint(lost))
		q, rem := new(big.Int), new(big.Int)
		q.QuoRem(n, factor, rem)
		side := new(big.Int).Lsh(rem, 1).Cmp(factor)
		negative := c.Sign != 0
		away := [6]bool{side > 0 || side == 0 && q.Bit(0) != 0, side >= 0, false, true, negative, !negative}[c.Mode]
		if rem.Sign() != 0 && away {
			q.Add(q, big.NewInt(1))
		}
		if q.BitLen() > width {
			q.Rsh(q, 1)
			exp++
		}
		n = q
	} else {
		n.Lsh(n, uint(-lost))
	}
	s := n.Text(16)
	if digits > 0 {
		s = s[:1] + "." + s[1:]
	}
	return fmt.Sprintf("0x%sp%+03d", s, exp)
}

func oracle(c fixture) string {
	b, p, x := "0", "0", "0x0p+00"
	if c.Kind == 1 {
		w := bits.Len64(c.Sig)
		padded := new(big.Int).Lsh(new(big.Int).SetUint64(c.Sig), uint(c.InputPrec-w))
		b = fmt.Sprintf("%sp%+d", padded.String(), c.Exp+w-c.InputPrec)
		hex := strconv.FormatUint(c.Sig<<uint((4-w%4)%4), 16)
		p = fmt.Sprintf("0x.%sp%+d", strings.TrimRight(hex, "0"), c.Exp+w)
		x = binaryHex(c)
	} else if c.OutPrec > 0 {
		x = "0x0." + strings.Repeat("0", c.OutPrec) + "p+00"
	}
	formats := []string{b, p, x}
	direct := []string{"-", "-", "-"}
	if c.Kind != 2 {
		for i, s := range formats {
			direct[i] = wire(append(bytes.Clone(c.Prefix), s...))
		}
	}
	suffix := func(text string) string {
		if c.Kind == 2 {
			if c.Sign == 0 {
				return "+Inf"
			}
			return "-Inf"
		}
		if c.Sign != 0 {
			return "-" + text
		}
		return text
	}
	out := direct
	for _, s := range formats {
		v := suffix(s)
		out = append(out, wire(append(bytes.Clone(c.Prefix), v...)), wire([]byte(v)))
	}
	return strings.Join(out, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-float-format-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			fmt.Fprint(&input, c.Kind, " ", c.Sign, " ", c.Sig, " ", c.Exp, " ", c.InputPrec, " ", c.Mode, " ", c.OutPrec)
			for _, b := range c.Prefix {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
			c.Want = oracle(*c)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-binary-format", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float formatting rows\n", label, len(rows))
	}
	var fixed []fixture
	for sign := range 2 {
		for mode := range 6 {
			for _, prec := range []int{math.MinInt, -1, 0, 1, 2, 15, 16, 17, 33} {
				for _, kind := range []int{0, 2} {
					fixed = append(fixed, fixture{Kind: kind, Sign: sign, Mode: mode, OutPrec: prec, Prefix: []byte{0, 255}})
				}
				for _, exp := range []int{-200, -10, -1, 0, 9, 200} {
					for _, sig := range []uint64{1, 17, 31, 33, 63, 255, 1 << 63, ^uint64(0)} {
						fixed = append(fixed, fixture{1, sign, exp, bits.Len64(sig) + mode, mode, prec, sig, []byte{0, 255}, ""})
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
				sig := r.Uint64()
				if sig == 0 {
					sig = 1
				}
				kind := 1
				if i%9 == 0 {
					kind = 2 * r.Intn(2)
				}
				prefix := make([]byte, r.Intn(9))
				_, err := r.Read(prefix)
				must(err)
				rows[i] = fixture{kind, r.Intn(2), r.Intn(401) - 200, bits.Len64(sig) + r.Intn(33), r.Intn(6), r.Intn(39) - 5, sig, prefix, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_BINARY_FORMAT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatBinaryFormat", "difftest/math/big/float-binary-format/testdata/format_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
