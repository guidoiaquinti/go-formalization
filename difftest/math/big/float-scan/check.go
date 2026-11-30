package main

import (
	"fmt"
	"io"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type numeral struct {
	text, cause, tail    string
	magnitude            uint64
	shift                int
	negative, earlyError bool
}

type fixture struct {
	numeral
	precision, mode int
	verb            rune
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
	p := c.precision
	if p == 0 && !c.earlyError {
		p = 64
	}
	sign := ""
	if c.negative {
		sign = "-"
	}
	accuracy := 0
	value := sign + "0"
	if c.magnitude != 0 {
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
	return fmt.Sprintf("%s:%d:%d:%d|%s|%s", value, p, c.mode, accuracy, wireError(c.cause), wireError(c.tail))
}

type scanCall struct {
	value *big.Float
	verb  rune
	err   error
	tail  string
}

func (c *scanCall) Scan(state fmt.ScanState, _ rune) error {
	c.err = c.value.Scan(state, c.verb)
	var tail strings.Builder
	for {
		r, _, err := state.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		tail.WriteRune(r)
	}
	c.tail = tail.String()
	return nil
}

func observed(c fixture) string {
	f := new(big.Float).SetPrec(uint(c.precision)).SetMode(big.RoundingMode(c.mode))
	call := scanCall{value: f, verb: c.verb}
	if n, err := fmt.Fscan(strings.NewReader(c.text), &call); n != 1 || err != nil {
		log.Fatalf("failed to capture direct Float.Scan: %d %v", n, err)
	}
	msg := ""
	if call.err != nil {
		msg = call.err.Error()
	}
	return fmt.Sprintf("%s:%d:%d:%d|%s|%s", f.Text('b', 0), f.Prec(), f.Mode(), f.Acc(), wireError(msg), wireError(call.tail))
}

func main() {
	noDigits := "number has no digits"
	separator := "'_' must separate successive digits"
	fixed := []numeral{
		{text: "", cause: "EOF", earlyError: true},
		{text: " 	\r\n", cause: "EOF", earlyError: true},
		{text: "\t-", cause: noDigits, negative: true, earlyError: true},
		{text: " +Inf ", cause: noDigits, tail: "Inf ", earlyError: true},
		{text: "-inf!", cause: noDigits, tail: "inf!", negative: true, earlyError: true},
		{text: "\vInf", cause: noDigits, tail: "Inf", earlyError: true},
		{text: "0b2", cause: noDigits, tail: "2", earlyError: true},
		{text: "_!", cause: noDigits, tail: "!", earlyError: true},
		{text: "1_.2!", cause: separator, tail: "!", earlyError: true},
		{text: "-1.2e+!", cause: noDigits, tail: "!", negative: true, earlyError: true},
		{text: "-1.2e-_2 b", cause: separator, tail: " b", negative: true, earlyError: true},
		{text: "1!", tail: "!", magnitude: 1},
		{text: "  \n-1.25.0", tail: ".0", magnitude: 5, shift: -2, negative: true},
		{text: "-0 next", tail: " next", negative: true},
		{text: "08", magnitude: 8},
		{text: "1.25e+2 extra", tail: " extra", magnitude: 125},
		{text: "-0x_1.8p-2!!", tail: "!!", magnitude: 3, shift: -3, negative: true},
		{text: "0b.101b", tail: "b", magnitude: 5, shift: -3},
		{text: "0O_7.4P+1 ", tail: " ", magnitude: 15},
		{text: "0xFeE", magnitude: 4078},
		{text: "1_2P+0x", tail: "x", magnitude: 12},
		{text: "1\x00!", tail: "\x00!", magnitude: 1},
	}
	verbs := []rune{'b', 'e', 'E', 'f', 'F', 'g', 'G', 'v', 'q', 'z'}
	precisions := []int{0, 1, 2, 7, 24, 53, 64, 128}
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		wants := make([]string, len(rows))
		for i, c := range rows {
			wants[i] = expected(c)
			if got := observed(c); got != wants[i] {
				log.Fatalf("%s row %d input %q: Go %q, want %q", label, i, c.text, got, wants[i])
			}
			fmt.Fprint(&input, c.precision, " ", c.mode, " ", c.verb)
			for j := range len(c.text) {
				fmt.Fprint(&input, " ", c.text[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-float-scan", len(rows), strings.NewReader(input.String())) {
			if got != wants[i] {
				log.Fatalf("%s row %d input %q: Lean %q, want %q", label, i, rows[i].text, got, wants[i])
			}
		}
		fmt.Printf("%s: %d Float.Scan rows\n", label, len(rows))
	}
	var boundaries []fixture
	for _, c := range fixed {
		for _, precision := range precisions {
			for mode := range 6 {
				for _, v := range verbs {
					boundaries = append(boundaries, fixture{c, precision, mode, v})
				}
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
				tail := ""
				if i%3 != 0 {
					tail = []string{"!", " next", "\x00!", ";2", "\n-0", "/3"}[r.Intn(6)]
				}
				space := []string{"", " ", "\t", " \r\n "}[r.Intn(4)]
				rows[i] = fixture{numeral{text: space + sign + text + tail, tail: tail, magnitude: m, shift: e, negative: negative},
					precisions[r.Intn(len(precisions))], r.Intn(6), verbs[r.Intn(len(verbs))]}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
