package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B int
	X, Y int64
	Want string
}

func leaf(tag int, id int64) string {
	switch tag {
	case 0:
		return "u"
	case 5:
		return fmt.Sprintf("(2:%d,(3:%d,4:%d))", id, id, id)
	case 8:
		return "nil"
	case 9:
		return "typedNilString"
	default:
		return fmt.Sprintf("%d:%d", tag, id)
	}
}

func expected(f fixture) string {
	a, b := leaf(f.A, f.X), leaf(f.B, f.Y)
	orders := [10]int{0, 2, 3, 4, 5, 6, 1, 1, -1, 1}
	join := "(" + a + "," + b + ")"
	switch {
	case f.A == 8:
		join = "panic"
	case f.A == 0:
		join = "u"
	case f.B == 8:
		join = "panic"
	case f.B == 0:
		join = "u"
	}
	mi, re, im, converted := "panic", "panic", "panic", "u"
	switch f.A {
	case 0:
		mi, re, im = "u", "u", "u"
	case 1, 2, 3, 4:
		mi, re, im, converted = "(1:0,"+a+")", a, "1:0", "("+a+",1:0)"
	case 5:
		re = leaf(2, f.X)
		im = "(" + leaf(3, f.X) + "," + leaf(4, f.X) + ")"
		converted = a
	}
	return strings.Join([]string{fmt.Sprint(orders[f.A]), join, mi, re, im, converted}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-components-")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := json.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			rows[i].Want = expected(rows[i])
			fmt.Fprintln(&input, rows[i].A, rows[i].B, rows[i].X, rows[i].Y)
		}
		for i, got := range check.LeanRows("godiff-go-constant-complex-components", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q want %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d observations\n", label, len(rows))
	}
	var fixed []fixture
	for a := range 10 {
		for b := range 10 {
			fixed = append(fixed, fixture{A: a, B: b, X: -1, Y: 1}, fixture{A: a, B: b, X: -(1 << 63), Y: 1<<63 - 1})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20_000)
		for i := range rows {
			rows[i] = fixture{A: random.Intn(10), B: random.Intn(10), X: -1 - random.Int63(), Y: 1 + (random.Int63() >> 1)}
		}
		compare(fmt.Sprintf("seed=%d", seed), rows)
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPLEX_COMPONENT_ROWS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanComplexComponents", "difftest/go/constant/complex-components/testdata/components_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
