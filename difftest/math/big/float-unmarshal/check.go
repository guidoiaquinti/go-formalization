package main

import (
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type numeral struct {
	text, cause string
	magnitude   uint64
	shift       int
	negative    bool
	earlyError  bool
	infinity    bool
}
type fixture struct {
	numeral
	precision, mode int
}

func decimal(m uint64, shift int) string {
	if shift >= 0 {
		return strconv.FormatUint(m<<shift, 10)
	}
	count := -shift
	for range count {
		m *= 5
	}
	digits := strconv.FormatUint(m, 10)
	if len(digits) <= count {
		digits = strings.Repeat("0", count+1-len(digits)) + digits
	}
	i := len(digits) - count
	return digits[:i] + "." + digits[i:]
}

func wireError(errorText string) string {
	cells := make([]string, len(errorText))
	for i := range len(errorText) {
		cells[i] = strconv.Itoa(int(errorText[i]))
	}
	return strings.Join(cells, ",")
}

func expected(c fixture) string {
	err := ""
	if c.cause != "" {
		err = "math/big: cannot unmarshal " + strconv.Quote(c.text) + " into a *big.Float (" + c.cause + ")"
	}
	p := c.precision
	if p == 0 && !c.earlyError && !c.infinity {
		p = 64
	}
	sign := ""
	if c.negative {
		sign = "-"
	}
	accuracy := 0
	value := sign + "0"
	if c.infinity {
		if sign == "" {
			sign = "+"
		}
		value = sign + "Inf"
	} else if c.magnitude != 0 {
		n := c.magnitude
		exp := c.shift
		if drop := bits.Len64(n) - p; drop > 0 {
			denom := uint64(1) << drop
			q, residual := n/denom, n%denom
			if residual != 0 {
				up := []bool{residual*2 > denom || residual*2 == denom && q%2 != 0,
					residual*2 >= denom, false, true, c.negative, !c.negative}[c.mode]
				accuracy = -1
				if up {
					q++
					accuracy = 1
				}
				if c.negative {
					accuracy = -accuracy
				}
			}
			n = q
			exp += drop
		}
		length := bits.Len64(n)
		if length > p {
			n >>= 1
			exp++
		}
		pad := p - bits.Len64(n)
		padded := new(big.Int).Lsh(new(big.Int).SetUint64(n), uint(pad))
		value = fmt.Sprintf("%s%sp%+d", sign, padded, exp-pad)
	}
	return fmt.Sprintf("%s:%d:%d:%d|%s", value, p, c.mode, accuracy, wireError(err))
}

func observed(c fixture) string {
	f := new(big.Float).SetPrec(uint(c.precision)).SetMode(big.RoundingMode(c.mode))
	err := f.UnmarshalText([]byte(c.text))
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return fmt.Sprintf("%s:%d:%d:%d|%s", f.Text('b', 0), f.Prec(), f.Mode(), f.Acc(), wireError(msg))
}

func main() {
	noDigits := "number has no digits"
	separator := "'_' must separate successive digits"
	fixed := []numeral{
		{text: "", cause: "EOF", earlyError: true},
		{text: "-", cause: noDigits, negative: true, earlyError: true},
		{text: "+", cause: noDigits, earlyError: true},
		{text: ".", cause: noDigits, earlyError: true},
		{text: "-0x.", cause: noDigits, negative: true, earlyError: true},
		{text: " 1", cause: noDigits, earlyError: true},
		{text: "1_.2", cause: separator, earlyError: true},
		{text: "-1.2e+", cause: noDigits, negative: true, earlyError: true},
		{text: "-1.2e-_2", cause: separator, negative: true, earlyError: true},
		{text: "1!", cause: "expected end of string, found '!'", magnitude: 1},
		{text: "-1.25.0", cause: "expected end of string, found '.'", magnitude: 5, shift: -2, negative: true},
		{text: "-0", negative: true},
		{text: "08", magnitude: 8},
		{text: "5.125", magnitude: 41, shift: -3},
		{text: "-0x_1.8p-2", magnitude: 3, shift: -3, negative: true},
		{text: "0b.101", magnitude: 5, shift: -3},
		{text: "0O_7.4P+1", magnitude: 15},
		{text: "+inf", infinity: true},
		{text: "-Inf", infinity: true, negative: true},
	}
	for _, b := range []byte{0, 7, 8, 9, 10, 11, 12, 13, 31, 34, 39, 92, 127} {
		fixed = append(fixed, numeral{text: "1" + string(b), cause: "expected end of string, found " + strconv.QuoteRune(rune(b)), magnitude: 1})
	}
	precisions := []int{0, 1, 2, 7, 24, 53, 64, 128}
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		wants := make([]string, len(rows))
		for i, c := range rows {
			wants[i] = expected(c)
			if got := observed(c); got != wants[i] {
				log.Fatalf("%s row %d input %q: Go %q, want %q", label, i, c.text, got, wants[i])
			}
			fmt.Fprint(&input, c.precision, " ", c.mode)
			for j := range len(c.text) {
				fmt.Fprint(&input, " ", c.text[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-float-unmarshal", len(rows), strings.NewReader(input.String())) {
			if got != wants[i] {
				log.Fatalf("%s row %d input %q: Lean %q, want %q", label, i, rows[i].text, got, wants[i])
			}
		}
		fmt.Printf("%s: %d Float.UnmarshalText rows\n", label, len(rows))
	}
	var boundaries []fixture
	for _, c := range fixed {
		for _, precision := range precisions {
			for mode := range 6 {
				boundaries = append(boundaries, fixture{c, precision, mode})
			}
		}
	}
	compare("fixed", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				m := uint64(r.Intn(1 << 20))
				e := r.Intn(25) - 12
				negative := r.Intn(2) == 0
				sign := "+"
				if negative {
					sign = "-"
				}
				text := decimal(m, e)
				if style := r.Intn(4); style != 0 {
					base := []int{0, 2, 8, 16}[style]
					prefix := []string{"", "0B", "0o", "0X"}[style]
					text = prefix + strconv.FormatUint(m, base) + fmt.Sprintf("P%+d", e)
				}
				cause := ""
				if i%7 == 0 {
					b := []byte{'!', ' ', 0, 34, 92, 9}[r.Intn(6)]
					text += string(b)
					cause = "expected end of string, found " + strconv.QuoteRune(rune(b))
				}
				rows[i] = fixture{numeral{text: sign + text, cause: cause, magnitude: m, shift: e, negative: negative},
					precisions[r.Intn(len(precisions))], r.Intn(6)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
