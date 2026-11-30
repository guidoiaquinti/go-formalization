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
	Exponent, N  int
	Digits, Want string
}

const sentinel = "\x00\xff"

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func state(length, exp int, backing string) string {
	return fmt.Sprintf("%d:%d:%s", length, exp, wire(backing))
}

func oracle(c fixture) string {
	m := c.Digits
	e, n := c.Exponent, c.N
	backing := m + sentinel
	visible := len(m)
	show := "0"
	if visible != 0 {
		switch {
		case e <= 0:
			show = "0." + strings.Repeat("0", -e) + m
		case e >= visible:
			show = m + strings.Repeat("0", e-visible)
		default:
			show = m[:e] + "." + m[e:]
		}
	}
	trimExp := e
	if visible == 0 {
		trimExp = 0
	}
	trimDigits := m
	if e%2 != 0 {
		trimDigits += "00"
	}
	trimmed := state(visible, trimExp, trimDigits+sentinel)
	at, should := byte('0'), "-"
	up, down := state(visible, e, backing), state(visible, e, backing)
	rounded := up
	if 0 <= n && n < visible {
		at = m[n]
		kept, discarded := m[:n], m[n:]
		mid := "5" + strings.Repeat("0", len(discarded)-1)
		cmp := strings.Compare(discarded, mid)
		shouldUp := cmp > 0 || cmp == 0 && n > 0 && (kept[n-1]-'0')%2 != 0
		should = strconv.FormatBool(shouldUp)
		cut := strings.TrimRight(kept, "0")
		cutExp := e
		if cut == "" {
			cutExp = 0
		}
		down = state(len(cut), cutExp, backing)
		numeric := new(big.Int)
		if n != 0 {
			if _, ok := numeric.SetString(kept, 10); !ok {
				log.Fatal("invalid normalized fixture")
			}
		}
		incremented := numeric.Add(numeric, big.NewInt(1)).String()
		top := strings.TrimRight(incremented, "0")
		newExp := e
		if len(incremented) > n {
			newExp++
		}
		changed := len(top) - 1
		up = state(len(top), newExp, backing[:changed]+top[changed:]+backing[changed+1:])
		rounded = down
		if shouldUp {
			rounded = up
		}
	}
	zeros := ""
	if e%2 != 0 {
		zeros = sentinel + m
	}
	zeros += strings.Repeat("0", max(0, n))
	return strings.Join([]string{wire(show), strconv.Itoa(int(at)), should, rounded, up, down, trimmed, wire(zeros)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-decimal-round-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			must(enc.Encode(c))
			fmt.Fprint(&input, c.Exponent, " ", c.N)
			for j := range len(c.Digits) {
				fmt.Fprint(&input, " ", c.Digits[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-decimal-round", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d decimal window rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, m := range []string{"", "1", "4", "5", "6", "9", "15", "25", "35", "95", "995", "9999", "105", "10001", "1499", "55001", "99999999999999999999999999999999"} {
		for _, e := range []int{-32, -1, 0, 1, len(m) - 1, len(m), len(m) + 1, 33} {
			for n := -2; n <= len(m)+2; n++ {
				fixed = append(fixed, fixture{Exponent: e, N: n, Digits: m})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			n := r.Intn(33)
			m := make([]byte, n)
			for k := range m {
				lo := 0
				if k == 0 || k == n-1 {
					lo = 1
				}
				m[k] = byte('0' + lo + r.Intn(10-lo))
			}
			rows[i] = fixture{Exponent: r.Intn(69) - 34, N: r.Intn(n+5) - 2, Digits: string(m)}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_DECIMAL_ROUND", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDecimalRound", "difftest/math/big/decimal-round/testdata/round_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
