package main

import (
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	text                             string
	base, used                       int
	coefficient                      uint64
	fraction, exponent, exponentBase int
	negative                         bool
	infinity                         bool
	absent                           bool
	err                              string
}

type fixture struct {
	input
	precision, mode int
}

func wireError(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func scale(n *big.Int, base, power int) *big.Int {
	return n.Mul(n, new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(power)), nil))
}

func binary(c fixture) string {
	p := c.precision
	if c.infinity {
		sign := "+"
		if c.negative {
			sign = "-"
		}
		return fmt.Sprintf("%sInf:%d:%d:0", sign, p, c.mode)
	}
	if p == 0 {
		p = 64
	}
	sign := ""
	if c.negative {
		sign = "-"
	}
	if c.coefficient == 0 {
		return fmt.Sprintf("%s0:%d:%d:0", sign, p, c.mode)
	}
	numerator := new(big.Int).SetUint64(c.coefficient)
	denominator := scale(big.NewInt(1), c.used, c.fraction)
	if c.exponent < 0 {
		scale(denominator, c.exponentBase, -c.exponent)
	} else {
		scale(numerator, c.exponentBase, c.exponent)
	}
	// Find the leading binary digit, then quantize the exact rational
	// at the spacing for the requested number of significand bits.
	leading := numerator.BitLen() - denominator.BitLen()
	if new(big.Int).Lsh(numerator, uint(max(0, -leading))).Cmp(new(big.Int).Lsh(denominator, uint(max(0, leading)))) < 0 {
		leading--
	}
	step := leading + 1 - p
	if step < 0 {
		numerator.Lsh(numerator, uint(-step))
	} else {
		denominator.Lsh(denominator, uint(step))
	}
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(numerator, denominator, r)
	accuracy := 0
	if r.Sign() != 0 {
		side := r.Lsh(r, 1).Cmp(denominator)
		take := []bool{side > 0 || side == 0 && q.Bit(0) != 0, side >= 0, false, true, c.negative, !c.negative}[c.mode]
		accuracy = -1
		if take {
			q.Add(q, big.NewInt(1))
			accuracy = 1
		}
		if c.negative {
			accuracy = -accuracy
		}
	}
	if q.BitLen() > p {
		q.Rsh(q, 1)
		step++
	}
	return fmt.Sprintf("%s%sp%+d:%d:%d:%d", sign, q, step, p, c.mode, accuracy)
}

func expected(c fixture) string {
	value := "-"
	if !c.absent {
		value = binary(c)
	}
	observation := fmt.Sprintf("%d:%s:%s", c.used, wireError(c.err), value)
	set := "-"
	if c.base == 0 && c.err == "" {
		set = value
	}
	return observation + "|" + observation + "|" + set
}

func seen(f *big.Float) string {
	if f == nil {
		return "-"
	}
	return fmt.Sprintf("%s:%d:%d:%d", f.Text('b', 0), f.Prec(), f.Mode(), f.Acc())
}

func observed(value *big.Float, base int, err error) string {
	message := ""
	if err != nil {
		message = err.Error()
	}
	return fmt.Sprintf("%d:%s:%s", base, wireError(message), seen(value))
}

func native(c fixture) string {
	z := new(big.Float).SetPrec(uint(c.precision)).SetMode(big.RoundingMode(c.mode))
	value, base, err := z.Parse(c.text, c.base)
	if value != nil && value != z {
		log.Fatal("Parse returned an unrelated receiver")
	}
	a := observed(value, base, err)
	value, base, err = big.ParseFloat(c.text, c.base, uint(c.precision), big.RoundingMode(c.mode))
	b := observed(value, base, err)
	set := "-"
	if c.base == 0 {
		z = new(big.Float).SetPrec(uint(c.precision)).SetMode(big.RoundingMode(c.mode))
		value, ok := z.SetString(c.text)
		if ok != (value != nil) || ok && value != z {
			log.Fatal("inconsistent SetString result")
		}
		set = seen(value)
	}
	return a + "|" + b + "|" + set
}

func main() {
	noDigits := "number has no digits"
	separator := "'_' must separate successive digits"
	fixed := []input{
		{text: "", absent: true, err: "EOF"},
		{text: "+", used: 10, absent: true, err: noDigits},
		{text: ".", used: 10, absent: true, err: noDigits},
		{text: "0x_", used: 16, absent: true, err: noDigits},
		{text: "0b2", used: 2, absent: true, err: noDigits},
		{text: "1__0", used: 10, absent: true, err: separator},
		{text: "1_.2", used: 10, absent: true, err: separator},
		{text: "1._2", used: 10, absent: true, err: separator},
		{text: "1e+", used: 10, absent: true, err: noDigits},
		{text: "1e_2", used: 10, absent: true, err: separator},
		{text: "1e+2_", used: 10, absent: true, err: separator},
		{text: "Inf!", used: 10, absent: true, err: noDigits},
		{text: "1!", base: 10, used: 10, coefficient: 1, err: "expected end of string, found '!'"},
		{text: "1!", used: 10, coefficient: 1, err: "expected end of string, found '!'"},
		{text: "1_2", base: 10, used: 10, coefficient: 1, err: "expected end of string, found '_'"},
		{text: "1.2.3", used: 10, coefficient: 12, fraction: 1, err: "expected end of string, found '.'"},
		{text: "1\t", used: 10, coefficient: 1, err: "expected end of string, found '\\t'"},
		{text: "08", used: 10, coefficient: 8},
		{text: "-0.00e+12", used: 10, negative: true, fraction: 2, exponent: 12, exponentBase: 10},
		{text: "+0b.101P-2", used: 2, coefficient: 5, fraction: 3, exponent: -2, exponentBase: 2},
		{text: "-0o_7.2e+1", used: 8, coefficient: 58, fraction: 1, negative: true, exponent: 1, exponentBase: 10},
		{text: "0x_1.efp-2", used: 16, coefficient: 495, fraction: 2, exponent: -2, exponentBase: 2},
		{text: "1e", base: 16, used: 16, coefficient: 30},
		{text: "1.1", base: 8, used: 8, coefficient: 9, fraction: 1},
		{text: "1.11", base: 2, used: 2, coefficient: 7, fraction: 2},
		{text: "0x1e", used: 16, coefficient: 30},
		{text: "1.e1_0", used: 10, coefficient: 1, exponent: 10, exponentBase: 10},
		{text: "1.e1_0", base: 10, used: 10, coefficient: 1, exponent: 1, exponentBase: 10, err: "expected end of string, found '_'"},
		{text: "inf", infinity: true},
		{text: "+Inf", infinity: true, base: 2},
		{text: "-Inf", infinity: true, negative: true},
	}
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		wants := make([]string, len(rows))
		for i, c := range rows {
			wants[i] = expected(c)
			if got := native(c); got != wants[i] {
				log.Fatalf("%s row %d %+v: pinned Go %q want %q", label, i, c, got, wants[i])
			}
			fmt.Fprint(&input, c.base, " ", c.precision, " ", c.mode)
			for j := range len(c.text) {
				fmt.Fprint(&input, " ", c.text[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-float-parse", len(rows), strings.NewReader(input.String())) {
			if got != wants[i] {
				log.Fatalf("%s row %d %+v: Lean %q want %q", label, i, rows[i], got, wants[i])
			}
		}
		fmt.Printf("%s: %d bounded Float parsing fixtures\n", label, len(rows))
	}
	var boundaries []fixture
	precisions := []int{0, 1, 2, 4, 24, 53, 64, 128}
	for _, c := range fixed {
		for _, p := range precisions {
			for mode := range 6 {
				boundaries = append(boundaries, fixture{c, p, mode})
			}
		}
	}
	compare("fixed", boundaries)
	for _, base := range []int{0, 10} {
		rows := make([]fixture, 33)
		for i := range rows {
			b := byte(i)
			if i == 32 {
				b = 127
			}
			rows[i] = fixture{input{text: "1" + string(b), base: base, used: 10, coefficient: 1,
				err: fmt.Sprintf("expected end of string, found %q", b)}, 64, 0}
		}
		compare(fmt.Sprintf("ASCII suffixes base=%d", base), rows)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				index := r.Intn(4)
				base := []int{2, 8, 10, 16}[index]
				prefix := []string{"0b", "0O", "", "0X"}[index]
				mantissa := uint64(r.Intn(1 << 20))
				fraction := r.Intn(5)
				digits := strconv.FormatUint(mantissa, base)
				if len(digits) <= fraction {
					digits = strings.Repeat("0", fraction+1-len(digits)) + digits
				}
				if fraction > 0 {
					j := len(digits) - fraction
					digits = digits[:j] + "." + digits[j:]
				}
				negative := r.Intn(2) == 0
				sign := "+"
				if negative {
					sign = "-"
				}
				if i%7 == 0 && prefix != "" {
					prefix += "_"
				}
				exp, expBase := r.Intn(25)-12, 2
				marker := "p"
				if base != 16 && r.Intn(2) == 0 {
					expBase = 10
					marker = "E"
				}
				text := sign + prefix + digits + marker + fmt.Sprintf("%+d", exp)
				c := input{text: text, used: base, coefficient: mantissa, fraction: fraction, exponent: exp, exponentBase: expBase, negative: negative}
				rows[i] = fixture{c, precisions[r.Intn(len(precisions))], r.Intn(6)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
