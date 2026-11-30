package main

import (
	"bufio"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value          string
	Base, Capacity int
	Nil            bool
	Prefix         []byte
	Want           string
}

func render(n *big.Int, base int, negative bool) []byte {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if n.Sign() == 0 {
		return []byte{'0'}
	}
	x := new(big.Int).Abs(n)
	rem := new(big.Int)
	divisor := big.NewInt(int64(base))
	var raw []byte
	for x.Sign() != 0 {
		x.QuoRem(x, divisor, rem)
		raw = append(raw, alphabet[rem.Uint64()])
	}
	if negative {
		raw = append(raw, '-')
	}
	slices.Reverse(raw)
	return raw
}

func oracle(c fixture) string {
	number, ok := new(big.Int).SetString(c.Value, 10)
	if !ok {
		log.Fatal(c.Value)
	}
	hexText := hex.EncodeToString
	var text, app, itoa, utoa string
	if c.Base < 2 || c.Base > 62 {
		text, app, itoa, utoa = "panic:invalid base", "panic:invalid base", "panic:invalid base", "panic:invalid base"
	} else {
		digits := render(number, c.Base, number.Sign() < 0)
		text = hexText(digits)
		app = hexText(append(slices.Clone(c.Prefix), digits...))
		itoa = text
		utoa = hexText(render(number, c.Base, false))
	}
	decimal := render(number, 10, number.Sign() < 0)
	json := decimal
	if c.Nil {
		decimal = []byte("<nil>")
		json = []byte("null")
		text = hexText(decimal)
		app = hexText(append(slices.Clone(c.Prefix), decimal...))
	}
	return strings.Join([]string{text, app, hexText(decimal), hexText(append(slices.Clone(c.Prefix), decimal...)),
		hexText(decimal), hexText(json), itoa, utoa}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-int-text-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			nilValue := 0
			if c.Nil {
				nilValue = 1
			}
			fmt.Fprint(&input, c.Value, " ", nilValue, " ", c.Base)
			for _, p := range c.Prefix {
				fmt.Fprint(&input, " ", p)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-text", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d formatting rows\n", label, len(rows))
	}
	var fixed []fixture
	for base := -1; base <= 64; base++ {
		for _, n := range []string{"0", "1", "-18", "-9223372036854775808", "61", "62", "18446744073709551616", "18446744073709551617"} {
			for _, isNil := range []bool{false, true} {
				for _, extra := range []int{0, 6, 96} {
					fixed = append(fixed, fixture{n, base, extra, isNil, []byte{255, 0, 'a'}, ""})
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
				n := big.NewInt(int64(r.Uint64()))
				n.Lsh(n, uint(r.Intn(255)))
				if i%3 == 0 {
					n.Add(n, new(big.Int).SetUint64(r.Uint64()))
				}
				prefix := make([]byte, r.Intn(12))
				r.Read(prefix)
				rows[i] = fixture{n.String(), r.Intn(66) - 1, r.Intn(80), i%9 == 0, prefix, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_TEXT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntText", "difftest/math/big/int-text/testdata/text_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
