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
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, D              string
	Precision, Length int
	Backing           []byte
	Want              string
}

func parse(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal("invalid integer fixture")
	}
	return n
}
func wire(data []byte) string {
	out := make([]string, len(data))
	for i, b := range data {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

func oracle(c fixture) string {
	d := c.D
	if d == "0" {
		d = "1"
	}
	full := c.N + "/" + d
	compact := full
	appendStages := []string{c.N, "/", d}
	if d == "1" {
		compact = c.N
		appendStages = []string{c.N}
	}
	appendText := func(chunks ...string) string {
		full := bytes.Clone(c.Backing)
		out := append([]byte(nil), full[:c.Length]...)
		reused := true
		for _, chunk := range chunks {
			out = append(out, chunk...)
			reused = reused && len(out) <= len(full)
			if reused {
				copy(full, out)
			}
		}
		return fmt.Sprintf("%s:%s:%t", wire(out), wire(full), reused)
	}
	n, den := parse(c.N), parse(d)
	abs := new(big.Int).Abs(n)
	p := max(0, c.Precision)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(p)), nil)
	// At scale p, adding half a denominator before division rounds ties upward.
	top := abs.Mul(abs, scale)
	top.Add(top, new(big.Int).Rsh(new(big.Int).Set(den), 1))
	digits := top.Quo(top, den).String()
	if p > 0 {
		if fill := p + 1 - len(digits); fill > 0 {
			digits = strings.Repeat("0", fill) + digits
		}
		at := len(digits) - p
		digits = digits[:at] + "." + digits[at:]
	}
	if n.Sign() < 0 {
		digits = "-" + digits
	}
	left := new(big.Int).Set(den)
	ten, one := big.NewInt(10), big.NewInt(1)
	steps := 0
	for {
		common := new(big.Int).GCD(nil, nil, left, ten)
		if common.Cmp(one) == 0 {
			break
		}
		steps++
		left.Quo(left, common)
	}
	return fmt.Sprintf("%s:true|%s:%t|%s|%s|%s|%s|%s|%s|%d:%t", c.N, d, c.D != "0",
		appendText(c.N, "/", d), full, compact, appendText(appendStages...), wire([]byte(compact)), digits, steps, left.Cmp(one) == 0)
}
func main() {
	f, err := os.CreateTemp("", "golean-big-rat-text")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, c.N, " ", c.D, " ", c.Precision, " ", c.Length)
			for _, b := range c.Backing {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-big-rat-text", len(cases), &input) {
			c := cases[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s row %d: Lean %q oracle %q", label, i, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rational text rows agree\n", label, len(cases))
	}
	values := [][2]string{{"0", "0"}, {"0", "1"}, {"-7", "1"}, {"7", "1"}, {"-1", "2"}, {"1", "8"}, {"-1", "8"}, {"999", "1000"}, {"-1", "999"}, {"1", "6"},
		{"1", "1220703125"}, {"1", "134217728"}, {"1", "1490116119384765625"}, {"123456789012345678901", "79"}}
	fixed := []fixture{
		{N: "3", D: "17", Length: 1, Backing: []byte{33, 99, 99}},
		{N: "7", D: "1", Length: 1, Backing: []byte{33, 99}},
	}
	for _, v := range values {
		for _, p := range []int{-10, -1, 0, 1, 2, 3, 8, 32} {
			for _, cap := range []int{0, 1, 2, 3, 4, 5, 9, 30, 80} {
				for _, l := range []int{0, min(1, cap), cap} {
					fixed = append(fixed, fixture{N: v[0], D: v[1], Precision: p, Length: l, Backing: bytes.Repeat([]byte{0x81}, cap)})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				var n, d string
				if i%4 == 0 {
					v := values[rng.Intn(len(values))]
					n, d = v[0], v[1]
				} else {
					raw := make([]byte, rng.Intn(17))
					_, err := rng.Read(raw)
					must(err)
					num := new(big.Int).SetBytes(raw)
					if rng.Intn(2) == 0 {
						num.Neg(num)
					}
					rat := new(big.Rat).SetFrac(num, big.NewInt(1+rng.Int63n(1<<36)))
					n, d = rat.Num().String(), rat.Denom().String()
				}
				backing := make([]byte, rng.Intn(65))
				_, err := rng.Read(backing)
				must(err)
				cases[i] = fixture{N: n, D: d, Precision: rng.Intn(39) - 6, Length: rng.Intn(len(backing) + 1), Backing: backing}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), cases)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_RAT_TEXT_ROWS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatText", "difftest/math/big/rat-text/testdata/bridge_test.go", "difftest/math/big/rat-text/testdata/text_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
