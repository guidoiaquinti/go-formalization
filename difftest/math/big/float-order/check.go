package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Form, Sign, Limbs int
	Exp               int32
	High, Low         uint64
}

type pair struct{ X, Y operand }

func (o operand) order() int {
	return [3][2]int{{0, 0}, {1, -1}, {2, -2}}[o.Form][o.Sign]
}

func (o operand) fraction() [16]byte {
	var fraction [16]byte
	binary.BigEndian.PutUint64(fraction[:8], o.High)
	if o.Limbs == 2 {
		binary.BigEndian.PutUint64(fraction[8:], o.Low)
	}
	return fraction
}

func want(p pair) string {
	u := "-"
	x, y := p.X.order(), p.Y.order()
	c := cmp.Compare(x, y)
	if p.X.Form == 1 && p.Y.Form == 1 {
		m := cmp.Compare(p.X.Exp, p.Y.Exp)
		if m == 0 {
			a, b := p.X.fraction(), p.Y.fraction()
			m = bytes.Compare(a[:], b[:])
		}
		u = fmt.Sprint(m)
		if x == y {
			c = x * m
		}
	}
	return fmt.Sprintf("%d|%d|%d|%s", x, y, c, u)
}

func main() {
	f, err := os.CreateTemp("", "golean-float-order-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []pair) {
		var input bytes.Buffer
		wantRows := make([]string, len(rows))
		for i, p := range rows {
			for _, o := range []operand{p.X, p.Y} {
				fmt.Fprint(&input, o.Form, " ", o.Sign, " ", o.Exp, " ", o.High, " ", o.Low, " ", o.Limbs, " ")
			}
			fmt.Fprintln(&input)
			wantRows[i] = want(p)
			must(enc.Encode(struct {
				X, Y operand
				Want string
			}{p.X, p.Y, wantRows[i]}))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-order", len(rows), &input) {
			if got != wantRows[i] {
				log.Fatalf("%s row %+v: got %q, want %q", label, rows[i], got, wantRows[i])
			}
		}
		fmt.Printf("%s: %d Float ordering rows\n", label, len(rows))
	}
	const top = 1 << 63
	fixed := []operand{{Form: 0}, {Form: 0, Sign: 1}, {Form: 2}, {Form: 2, Sign: 1}}
	for _, exp := range []int32{math.MinInt32, -1, 0, 1, math.MaxInt32} {
		for sign := range 2 {
			fixed = append(fixed,
				operand{1, sign, 1, exp, top, 0},
				operand{1, sign, 2, exp, top, 0},
				operand{1, sign, 2, exp, top, 1},
				operand{1, sign, 1, exp, top + 1, 0},
				operand{1, sign, 2, exp, math.MaxUint64, math.MaxUint64})
		}
	}
	var fixedRows []pair
	for _, x := range fixed {
		for _, y := range fixed {
			fixedRows = append(fixedRows, pair{x, y})
		}
	}
	compare("fixed boundaries", fixedRows)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		draw := func() operand {
			return operand{r.Intn(3), r.Intn(2), 1 + r.Intn(2), int32(r.Uint32()), r.Uint64() | top, r.Uint64()}
		}
		for block := range 4 {
			rows := make([]pair, 5000)
			for i := range rows {
				x, y := draw(), draw()
				switch i % 5 {
				case 1:
					x.Form, y.Form = 1, 1
					y.Sign, y.Exp = x.Sign, x.Exp
				case 2:
					x.Form, y.Form = 1, 1
					y.Exp, y.High = x.Exp, x.High
				case 3:
					x.Form = 1
					y = x
				case 4:
					x.Form, y.Form = 1, 1
					y.Sign = x.Sign
				}
				rows[i] = pair{x, y}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_ORDER", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatOrder", "difftest/math/big/float-order/testdata/order_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
