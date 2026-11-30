package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	strings.Builder
	width, precision, flags int
}

func (s *state) Width() (int, bool)     { return max(0, s.width), s.width >= 0 }
func (s *state) Precision() (int, bool) { return max(0, s.precision), s.precision >= 0 }
func (s *state) Flag(c int) bool {
	i := strings.IndexByte("+ -0", byte(c))
	return i >= 0 && s.flags&(1<<i) != 0
}

type input struct {
	Kind, Negative, Scale, Precision, Mode int
	Value                                  *big.Int
	Verb                                   rune
	Width, Requested, Flags                int
}

func value(c input) *big.Float {
	x := new(big.Float).SetPrec(uint(c.Precision)).SetMode(big.RoundingMode(c.Mode))
	switch c.Kind {
	case 2:
		return x.SetInf(c.Negative != 0)
	case 1:
		x.SetInt(c.Value)
		if c.Negative != 0 {
			x.Neg(x)
		}
		return x.SetMantExp(x, c.Scale)
	default:
		return x.SetFloat64(math.Copysign(0, float64(1-2*c.Negative)))
	}
}

func reference(x *big.Float, c input) string {
	verb, p := c.Verb, c.Requested
	if verb == 'v' {
		verb = 'g'
	}
	if verb == 'F' {
		verb = 'f'
	}
	if !strings.ContainsRune("eEfbpxgG", verb) {
		return fmt.Sprintf("%%!%c(*big.Float=%s)", verb, x.Text('g', 10))
	}
	if p < 0 && verb != 'g' && verb != 'G' {
		p = 6
	}
	text := x.Text(byte(verb), p)
	sign, body := "", text
	switch text[0] {
	case '-':
		sign, body = "-", text[1:]
	case '+':
		sign, body = "+", text[1:]
		if c.Flags&2 != 0 {
			sign = " "
		}
	default:
		if c.Flags&1 != 0 {
			sign = "+"
		} else if c.Flags&2 != 0 {
			sign = " "
		}
	}
	count := max(0, c.Width-len(body)-len(sign))
	spaces := strings.Repeat(" ", count)
	if c.Flags&8 != 0 && !x.IsInf() {
		return sign + strings.Repeat("0", count) + body
	}
	if c.Flags&4 != 0 {
		return sign + body + spaces
	}
	return spaces + sign + body
}

func compare(label string, rows []input) {
	var text strings.Builder
	for _, c := range rows {
		fmt.Fprintln(&text, c.Kind, c.Negative, c.Value, c.Scale, c.Precision, c.Mode, c.Verb, max(c.Width, 0), c.Requested, c.Flags)
	}
	for i, got := range check.LeanRows("godiff-math-big-float-formatter", len(rows), strings.NewReader(text.String())) {
		c := rows[i]
		x := value(c)
		before := x.Text('p', 0)
		s := &state{width: c.Width, precision: c.Requested, flags: c.Flags}
		x.Format(s, c.Verb)
		want := reference(x, c)
		if s.String() != want || got != want || x.Text('p', 0) != before {
			log.Fatalf("%s row %d %+v: Go %q Lean %q reference %q", label, i, c, s.String(), got, want)
		}
	}
	fmt.Printf("%s: %d direct Float.Format cases\n", label, len(rows))
}

func main() {
	verbs := []rune("eEfgGbp xFvsπ")
	var fixed []input
	n := big.NewInt(65)
	for kind := range 3 {
		for neg := range 2 {
			for _, verb := range verbs {
				for flags := range 16 {
					for _, p := range []int{-1, 0, 3} {
						for _, width := range []int{-1, 0, 24} {
							fixed = append(fixed, input{kind, neg, -4, 7, 0, n, verb, width, p, flags})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				bits := 1 + r.Intn(96)
				x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
				x.SetBit(x, bits-1, 1)
				kind := 1
				if i%11 == 0 {
					kind = r.Intn(3)
				}
				rows[i] = input{kind, r.Intn(2), r.Intn(257) - 128, bits + r.Intn(8), r.Intn(6), x,
					verbs[r.Intn(len(verbs))], r.Intn(49) - 1, r.Intn(15) - 1, r.Intn(16)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
