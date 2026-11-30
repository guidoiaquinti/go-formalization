package main

import (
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

type operand struct {
	Mantissa string
	Words    int
	Exponent int32
}

type input struct {
	X, Y                             operand
	Negative, Precision, Mode, Alias int
	OldExponent                      int32
	Want                             string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func ordered(x, y operand) (operand, operand) {
	if x.Exponent != y.Exponent {
		if x.Exponent < y.Exponent {
			return y, x
		}
		return x, y
	}
	a, _ := new(big.Int).SetString(x.Mantissa, 10)
	b, _ := new(big.Int).SetString(y.Mantissa, 10)
	a.Lsh(a, uint(y.Words*strconv.IntSize))
	b.Lsh(b, uint(x.Words*strconv.IntSize))
	if a.Cmp(b) < 0 {
		return y, x
	}
	return x, y
}

func scale(value *big.Rat, exponent int) *big.Rat {
	power := func(n int) *big.Rat {
		return new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(n)))
	}
	if exponent < 0 {
		return new(big.Rat).Quo(value, power(-exponent))
	}
	return new(big.Rat).Mul(value, power(exponent))
}

func magnitude(x operand) *big.Rat {
	integer, _ := new(big.Int).SetString(x.Mantissa, 10)
	return scale(new(big.Rat).SetInt(integer), int(x.Exponent)-x.Words*strconv.IntSize)
}

func quantize(value *big.Rat, precision, mode, sign int) (*big.Rat, int) {
	if value.Sign() == 0 {
		return value, 0
	}
	estimate := value.Num().BitLen() - value.Denom().BitLen()
	if value.Cmp(scale(big.NewRat(1, 1), estimate)) < 0 {
		estimate--
	}
	step := estimate + 1 - precision
	units := scale(value, -step)
	n := new(big.Int).Quo(units.Num(), units.Denom())
	low := new(big.Rat).SetInt(n)
	if units.Cmp(low) == 0 {
		return value, 0
	}
	high := new(big.Rat).Add(low, big.NewRat(1, 1))
	near := new(big.Rat).Sub(units, low).Cmp(new(big.Rat).Sub(high, units))
	inc := []bool{near > 0 || near == 0 && n.Bit(0) == 1,
		near >= 0, false, true, sign == 1, sign == 0}[mode]
	if inc {
		return scale(high, step), 1 - 2*sign
	}
	return scale(low, step), 2*sign - 1
}

func compareRational(c input, result string) {
	if c.X.Exponent < -128 || c.X.Exponent > 128 || c.Y.Exponent < -128 || c.Y.Exponent > 128 {
		return
	}
	x, y := magnitude(c.X), magnitude(c.Y)
	values := []*big.Rat{new(big.Rat).Add(x, y), new(big.Rat).Sub(x, y),
		new(big.Rat).Mul(x, y), new(big.Rat).Quo(x, y)}
	for i, item := range strings.Split(result, "|") {
		var form, sign, acc int
		var state operand
		n, err := fmt.Sscanf(strings.ReplaceAll(item, ":", " "), "%d %d %d %d %d %s",
			&form, &sign, &state.Exponent, &acc, &state.Words, &state.Mantissa)
		if err != nil || n != 6 {
			log.Fatalf("invalid model state %q", item)
		}
		want, accuracy := quantize(values[i], c.Precision, c.Mode, c.Negative)
		expectedSign := c.Negative
		if want.Sign() == 0 {
			expectedSign = 0
		}
		if sign != expectedSign || acc != accuracy ||
			(form == 0) != (want.Sign() == 0) || form == 2 || magnitude(state).Cmp(want) != 0 {
			log.Fatalf("rational oracle for row %+v operation %d: got %q, want %s (accuracy %d)", c, i, item, want, accuracy)
		}
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-float-unsigned-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for i := range rows {
			c := &rows[i]
			switch c.Alias {
			case 1:
				c.OldExponent = c.X.Exponent
			case 2:
				c.OldExponent = c.Y.Exponent
			}
			fmt.Fprintln(&text, strconv.IntSize, c.Negative, c.Precision, c.Mode, c.OldExponent,
				c.X.Mantissa, c.X.Words, c.X.Exponent, c.Y.Mantissa, c.Y.Words, c.Y.Exponent)
		}
		for i, got := range check.LeanRows("godiff-math-big-float-unsigned", len(rows), strings.NewReader(text.String())) {
			compareRational(rows[i], got)
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d unsigned magnitude rows\n", label, len(rows))
	}
	const width = strconv.IntSize
	var fixed []input
	for _, exp := range []int32{-100, 0, 100, big.MinExp, big.MaxExp} {
		for _, bits := range []int{width, 2 * width, 3 * width} {
			top := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
			all := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
			x := operand{all.String(), bits / width, exp}
			for yIndex, y := range []operand{{top.String(), bits / width, exp}, x} {
				for mode := range 6 {
					for alias := range 4 {
						if alias == 3 && yIndex == 0 {
							continue
						}
						for _, precision := range []int{1, width - 1, width, width + 1, bits + 1} {
							fixed = append(fixed, input{x, y, mode % 2, precision, mode, alias, -17, ""})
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
				makeOperand := func() operand {
					words := 1 + r.Intn(3)
					m := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(words*width)))
					m.SetBit(m, words*width-1, 1)
					return operand{m.String(), words, int32(r.Intn(201)) - 100}
				}
				x, y := ordered(makeOperand(), makeOperand())
				alias := r.Intn(4)
				if alias == 3 {
					y = x
				}
				rows[i] = input{x, y, r.Intn(2), 1 + r.Intn(3*width+1), r.Intn(6), alias, -17, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_UNSIGNED", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatUnsigned", "difftest/math/big/float-unsigned/testdata/unsigned_test.go"))
}
