package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ X, Y, Want string }

func expected(x, y string) string {
	xLabel, yLabel := "first", "second"
	if x == "" {
		xLabel = "empty"
	}
	if y == "" {
		yLabel = "empty"
	}
	if x == y {
		return xLabel + "|" + xLabel
	}
	for i := 0; i < min(len(x), len(y)); i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return xLabel + "|" + yLabel
			}
			return yLabel + "|" + xLabel
		}
	}
	if len(x) < len(y) {
		return xLabel + "|" + yLabel
	}
	return yLabel + "|" + xLabel
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-string-order-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for i := range cases {
			c := &cases[i]
			c.Want = expected(c.X, c.Y)
			must(enc.Encode(c))
			fmt.Fprint(&input, len(c.X))
			for i := range len(c.X) {
				fmt.Fprint(&input, " ", c.X[i])
			}
			for i := range len(c.Y) {
				fmt.Fprint(&input, " ", c.Y[i])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-string-order", len(cases), &input) {
			if c := cases[i]; got != c.Want {
				log.Fatalf("%s (%q,%q): Lean = %q, want %q", label, c.X, c.Y, got, c.Want)
			}
		}
		fmt.Printf("%s: %d Lean byte-order and operand receipts\n", label, len(cases))
	}
	pool := []string{"", "\x00", "\x00\x01", "a", "a\x00", "aa", "ab", "É", "𝔄", "\x7f", "\x80", "\xff", "\xc3", "\xc3\xff"}
	var fixed []fixture
	for _, x := range pool {
		for _, y := range pool {
			fixed = append(fixed, fixture{X: x, Y: y})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		raw := func() string {
			data := make([]byte, rng.Intn(65))
			_, _ = rng.Read(data)
			return string(data)
		}
		cases := make([]fixture, 20000)
		for i := range cases {
			x := raw()
			y := raw()
			switch i % 4 {
			case 0:
				y = x
			case 1:
				y = x[:rng.Intn(len(x)+1)]
			case 2:
				prefix := x[:rng.Intn(len(x)+1)]
				x, y = prefix+x, prefix+y
			}
			cases[i] = fixture{X: x, Y: y}
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_STRING_ORDER", file.Name()))
	const data = "difftest/runtime/string-order/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanStringOrder", data+"export_test.go", data+"string_order_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
