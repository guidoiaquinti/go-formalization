package main

import (
	"bufio"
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

type fixture struct {
	Tag  int
	N, D string
	Raw  []byte
	Want string
}

func oracle(c fixture) string {
	n, _ := new(big.Int).SetString(c.N, 10)
	d, _ := new(big.Int).SetString(c.D, 10)
	result, direct := "unknown", "-"
	switch c.Tag {
	case 0:
		result = fmt.Sprintf("bool:%t", n.Sign() != 0)
	case 1:
		parts := make([]string, len(c.Raw))
		for i, b := range c.Raw {
			parts[i] = strconv.Itoa(int(b))
		}
		result = "string:" + strings.Join(parts, ",")
	case 2:
		result = "small:" + n.String()
	case 3:
		if n.IsInt64() {
			result = "small:" + n.String()
		} else {
			result = "large:" + n.String() + ":true"
		}
	case 4, 5:
		r := new(big.Rat).SetFrac(n, d)
		switch {
		case c.Tag == 4 && r.Num().BitLen() < 4096 && r.Denom().BitLen() < 4096:
			result = "rat:" + r.String()
		case c.Tag == 5:
			result = fmt.Sprintf("float:%s:%t", r, r.Sign() != 0)
		default:
			f := new(big.Float).SetPrec(512).SetRat(r)
			rounded, _ := f.Rat(nil)
			result = "float:" + rounded.String() + ":false"
		}
		if c.Tag == 4 {
			direct = result
		}
	case 7, 8, 9:
		result = "panic"
	case 11:
		result = "float:0/1:false"
	}
	return result + "|" + direct
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-make-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, c.Tag, " ", c.N, " ", c.D)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-make", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d constructor rows\n", label, len(rows))
	}
	fixed := []fixture{{Tag: 11, N: "0", D: "1"}}
	for tag := range 11 {
		for _, n := range []string{"-9223372036854775808", "-1", "0", "1", "9223372036854775807"} {
			for _, d := range []string{"1", "2", "4", "64"} {
				fixed = append(fixed, fixture{tag, n, d, []byte{0, 255, 'x'}, ""})
			}
		}
	}
	// Both sides of the reduced component threshold, and 512-bit halfway cases.
	for _, p := range []uint{4094, 4095, 4096, 4120} {
		large := new(big.Int).Lsh(big.NewInt(1), p)
		for _, delta := range []int64{-1, 0, 1} {
			x := new(big.Int).Add(large, big.NewInt(delta))
			fixed = append(fixed, fixture{Tag: 4, N: x.String(), D: "3"}, fixture{Tag: 4, N: "-3", D: x.String()})
		}
		for _, high := range []int64{0, 1} {
			x := new(big.Int).Add(large, new(big.Int).Lsh(big.NewInt(1+2*high), p-512))
			fixed = append(fixed, fixture{Tag: 4, N: x.String(), D: "1"})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 10000)
			for i := range rows {
				n := big.NewInt(int64(r.Uint64()))
				tag := 4
				if i%2 != 0 {
					tag = r.Intn(11)
				}
				if tag == 3 {
					n.Lsh(n, uint(r.Intn(145)))
				}
				d := strconv.FormatInt(1<<r.Intn(20), 10)
				if tag == 4 {
					d = strconv.FormatInt(1+r.Int63n(1<<32), 10)
				}
				raw := make([]byte, r.Intn(14))
				r.Read(raw)
				rows[i] = fixture{tag, n.String(), d, raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
			threshold := make([]fixture, 64)
			for i := range threshold {
				n := new(big.Int).Lsh(big.NewInt(1), uint(4090+r.Intn(50)))
				n.Add(n, new(big.Int).SetUint64(r.Uint64()))
				small := strconv.FormatInt(1+r.Int63n(10000), 10)
				a, b := n.String(), small
				if i%2 == 0 {
					a, b = small, n.String()
				}
				if i%4 < 2 {
					a = "-" + a
				}
				threshold[i] = fixture{Tag: 4, N: a, D: b}
			}
			compare(fmt.Sprintf("threshold seed=%d block=%d", seed, block), threshold)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MAKE", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantMake", "difftest/go/constant/make/testdata/make_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
