package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type specimen struct {
	Tag         int
	N, D, I, ID int64
	Raw         []byte
}
type fixture struct {
	Op   int
	A, B specimen
	Want bool
}

func oracle(c fixture) bool {
	a, b := c.A, c.B
	if a.Tag == 0 || b.Tag == 0 {
		return false
	}
	order := 0
	switch {
	case a.Tag == 1:
		order = compareInt64(a.N, b.N)
	case a.Tag == 2:
		order = bytes.Compare(a.Raw, b.Raw)
	default:
		order = big.NewRat(a.N, a.D).Cmp(big.NewRat(b.N, b.D))
		if a.Tag == 6 || b.Tag == 6 {
			if order == 0 {
				order = big.NewRat(a.I, a.ID).Cmp(big.NewRat(b.I, b.ID))
			}
		}
	}
	return [...]bool{order == 0, order != 0, order < 0, order <= 0, order > 0, order >= 0}[c.Op]
}

func compareInt64(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-compare-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			a, b := c.A, c.B
			fmt.Fprint(&input, c.Op, " ", a.Tag, " ", a.N, " ", a.D, " ", a.I, " ", a.ID, " ", b.Tag, " ", b.N, " ", b.D, " ", b.I, " ", b.ID, " ", len(a.Raw))
			for _, raw := range [][]byte{a.Raw, b.Raw} {
				for _, v := range raw {
					fmt.Fprint(&input, " ", v)
				}
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-compare", len(rows), strings.NewReader(input.String())) {
			if got != fmt.Sprint(rows[i].Want) {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d comparison rows\n", label, len(rows))
	}
	valid := func(a, b specimen, op int) bool {
		if a.Tag == 0 || b.Tag == 0 {
			return true
		}
		if a.Tag <= 2 || b.Tag <= 2 {
			return a.Tag == b.Tag && (a.Tag != 1 || op < 2)
		}
		return (a.Tag != 6 && b.Tag != 6) || op < 2
	}
	var fixed []fixture
	specimens := []specimen{
		{0, 0, 1, 0, 1, nil}, {1, 0, 1, 0, 1, nil}, {1, 1, 1, 0, 1, nil},
		{2, 0, 1, 0, 1, nil}, {2, 0, 1, 0, 1, []byte{0, 255}}, {2, 0, 1, 0, 1, []byte{128}},
		{3, -1 << 63, 1, 0, 1, nil}, {3, 1, 1, 0, 1, nil}, {4, 1, 1, 0, 1, nil}, {4, 1<<63 - 1, 1, 0, 1, nil},
		{5, 2, 2, 0, 1, nil}, {5, 1, 2, 0, 1, nil}, {6, 1, 1, 0, 1, nil}, {6, 1, 1, 1, 4, nil}, {7, 2, 2, 0, 1, nil},
	}
	for _, a := range specimens {
		for _, b := range specimens {
			for op := range 6 {
				if valid(a, b, op) {
					fixed = append(fixed, fixture{op, a, b, false})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		value := func(tag int) specimen {
			v := specimen{Tag: tag, N: int64(r.Uint64()), D: 1, ID: 1}
			switch tag {
			case 1:
				v.N &= 1
			case 2:
				v.Raw = make([]byte, r.Intn(19))
				r.Read(v.Raw)
			case 5, 6, 7:
				v.D = 1 << r.Intn(20)
				if tag == 6 {
					v.I = int64(r.Uint64())
					v.ID = 1 << r.Intn(20)
				}
			}
			return v
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				op := r.Intn(6)
				a, b := value(r.Intn(8)), value(r.Intn(8))
				for !valid(a, b, op) {
					b = value(r.Intn(8))
				}
				if i%4 == 0 {
					b = a
				}
				if !valid(a, b, op) {
					op %= 2
				}
				rows[i] = fixture{op, a, b, false}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_COMPARE", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantCompare", "difftest/go/constant/compare/testdata/compare_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
