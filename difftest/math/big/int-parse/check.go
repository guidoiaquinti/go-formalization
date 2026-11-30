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
	Base int
	Text string
	Want string
}

func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func sign(s string) (bool, string, string) {
	if s == "" {
		return false, "EOF", s
	}
	if trimmed, ok := strings.CutPrefix(s, "-"); ok {
		return true, "", trimmed
	}
	return false, "", strings.TrimPrefix(s, "+")
}

func magnitude(s string, base int) (value string, actual, count int, err, rest string) {
	actual = base
	explicitPrefix, legacyPrefix := false, false
	const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if base == 0 {
		actual = 10
		if len(s) > 1 && s[0] == '0' {
			explicitPrefix = true
			switch s[1] {
			case 'b', 'B':
				actual = 2
			case 'o', 'O':
				actual = 8
			case 'x', 'X':
				actual = 16
			default:
				actual = 8
				legacyPrefix = true
				explicitPrefix = false
			}
			if explicitPrefix {
				s = s[2:]
			} else {
				s = s[1:]
			}
		}
	}
	allowed := digits[:actual]
	if actual <= 36 && actual > 10 {
		allowed += strings.ToUpper(digits[10:actual])
	}
	if base == 0 {
		allowed += "_"
	}
	end := strings.IndexFunc(s, func(r rune) bool { return !strings.ContainsRune(allowed, r) })
	if end < 0 {
		end = len(s)
	}
	token, rest := s[:end], s[end:]
	digitText := strings.ReplaceAll(token, "_", "")
	count = len(digitText)
	bad := strings.Contains(token, "__") || strings.HasSuffix(token, "_") ||
		(strings.HasPrefix(token, "_") && !explicitPrefix && !legacyPrefix)
	if bad {
		err = "'_' must separate successive digits"
	}
	if count == 0 {
		if legacyPrefix {
			return "0", 10, 1, err, rest
		}
		return "0", actual, 0, "number has no digits", rest
	}
	// Interpret the token from least-significant digit upward using an
	// explicit place value, independently of Go's scanner and Lean's Horner fold.
	n := new(big.Int)
	place := big.NewInt(1)
	factor := big.NewInt(int64(actual))
	for i := len(digitText) - 1; i >= 0; i-- {
		d := digitText[i]
		if actual <= 36 && 'A' <= d && d <= 'Z' {
			d += 'a' - 'A'
		}
		n.Add(n, new(big.Int).Mul(place, big.NewInt(int64(strings.IndexByte(digits, d)))))
		place.Mul(place, factor)
	}
	return n.String(), actual, count, err, rest
}

func oracle(c fixture) string {
	neg, signError, unsigned := sign(c.Text)
	m, b, n, e, rest := magnitude(c.Text, c.Base)
	natural := fmt.Sprintf("%s:%d:%d:%s:%s", m, b, n, e, wire(rest))
	v, b, err, rest := "-", 0, signError, unsigned
	if err == "" {
		v, b, _, err, rest = magnitude(unsigned, c.Base)
		if err != "" {
			v = "-"
		} else if neg && v != "0" {
			v = "-" + v
		}
	}
	scanned := fmt.Sprintf("%s:%d:%s:%s", v, b, err, wire(rest))
	if v != "-" && rest != "" {
		v, rest = "-", rest[1:]
	}
	return fmt.Sprintf("%t:%s:%s|%s|%s|%s:%s|%s", neg, signError, wire(unsigned), natural, scanned, v, wire(rest), v)
}

func main() {
	f, err := os.CreateTemp("", "golean-int-parse-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	e := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			must(e.Encode(c))
			fmt.Fprint(&input, c.Base)
			for j := range len(c.Text) {
				fmt.Fprint(&input, " ", c.Text[j])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-math-big-int-parse", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean got %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d rows matched oracle\n", label, len(rows))
	}
	bases := []int{0}
	for base := 2; base <= 62; base++ {
		bases = append(bases, base)
	}
	var fixed []fixture
	for _, b := range bases {
		for _, s := range []string{"", "+", "-", "0", "-0", "+0", "00", "08", "0008", "0_", "0__", "0_7", "0_8", "_1", "1_", "1__2", "1_2", "0b", "0B_1", "0o_7", "0O8", "0x", "0X_Ff", "0X__Ff", "0x_f!", "0x+1", "+0xff", "-077!", " 10", "1\r\n", "12é", "12\x00", "\xff", "A", "Z", "a", "z", "1.2", "+-1", "10000000000000000000000000000000000000000"} {
			fixed = append(fixed, fixture{Base: b, Text: s})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			base := bases[r.Intn(len(bases))]
			chars := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
			n := base
			if n == 0 {
				n = 10
			}
			var s strings.Builder
			s.WriteString([]string{"", "", "+", "-", "0", "0B", "0O", "0x", "-0x"}[r.Intn(9)])
			for range r.Intn(72) {
				switch r.Intn(12) {
				case 0:
					s.WriteByte(byte(r.Intn(256)))
				case 1:
					s.WriteByte('_')
				default:
					s.WriteByte(chars[r.Intn(n)])
				}
			}
			if i%4 == 0 {
				s.WriteString("!suffix")
			}
			rows[i] = fixture{Base: base, Text: s.String()}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_PARSE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntParse", "difftest/math/big/int-parse/testdata/parse_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
