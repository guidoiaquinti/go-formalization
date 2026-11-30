package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type decimal struct {
	Digits              string
	Point               int
	Negative, Truncated bool
}
type fixture struct {
	Start                    decimal
	Distance, Short          int
	Left, Right, Input, Want string
}

func (d decimal) String() string {
	return fmt.Sprintf("%d,%d,%t,%t,%s", len(d.Digits), d.Point, d.Negative, d.Truncated, d.Digits)
}

func power(base, exp int) *big.Int {
	return new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(exp)), nil)
}

func scale(d decimal, shift int) decimal {
	if d.Digits == "" {
		return d
	}
	coefficient, ok := new(big.Int).SetString(d.Digits, 10)
	if !ok {
		log.Fatal("invalid decimal fixture")
	}
	q := new(big.Rat).SetInt(coefficient)
	place := d.Point - len(d.Digits)
	if place >= 0 {
		q.Mul(q, new(big.Rat).SetInt(power(10, place)))
	} else {
		q.Quo(q, new(big.Rat).SetInt(power(10, -place)))
	}
	if shift >= 0 {
		q.Mul(q, new(big.Rat).SetInt(power(2, shift)))
	} else {
		q.Quo(q, new(big.Rat).SetInt(power(2, -shift)))
	}
	text := q.FloatString(max(0, -place) + max(0, -shift))
	whole, fraction, _ := strings.Cut(text, ".")
	all := whole + fraction
	significant := strings.TrimLeft(all, "0")
	dp := len(whole) - (len(all) - len(significant))
	if len(significant) > 800 {
		if strings.Trim(significant[800:], "0") != "" {
			d.Truncated = true
		}
		significant = significant[:800]
	}
	d.Digits = strings.TrimRight(significant, "0")
	d.Point = dp
	if d.Digits == "" {
		d.Point = 0
	}
	return d
}

func shift(d decimal, amount int) decimal {
	if amount == 0 || d.Digits == "" {
		return d
	}
	limit := strconv.IntSize - 4
	chunk := limit
	if amount < 0 {
		chunk = -chunk
	}
	for amount > limit || amount < -limit {
		d = scale(d, chunk)
		amount -= chunk
	}
	return scale(d, amount)
}

var mantissa = regexp.MustCompile("^[0-9_]*(?:[.][0-9_]*)?")
var exponent = regexp.MustCompile("^[0-9][0-9_]*")

func parse(d decimal, input string) (decimal, bool) {
	d.Negative, d.Truncated = false, false
	if input != "" && (input[0] == '-' || input[0] == '+') {
		d.Negative = input[0] == '-'
		input = input[1:]
	}
	head := mantissa.FindString(input)
	tail := input[len(head):]
	before, after, dot := strings.Cut(head, ".")
	first := strings.ReplaceAll(before, "_", "")
	last := strings.ReplaceAll(after, "_", "")
	add := func(digits string) {
		if d.Digits == "" {
			trimmed := strings.TrimLeft(digits, "0")
			d.Point -= len(digits) - len(trimmed)
			digits = trimmed
		}
		fit := min(len(digits), 800-len(d.Digits))
		d.Digits += digits[:fit]
		if strings.Trim(digits[fit:], "0") != "" {
			d.Truncated = true
		}
	}
	add(first)
	if dot {
		d.Point = len(d.Digits)
		add(last)
	}
	if len(first)+len(last) == 0 || dot && strings.HasPrefix(tail, ".") {
		return d, false
	}
	if !dot {
		d.Point = len(d.Digits)
	}
	if tail == "" {
		return d, true
	}
	if tail[0] != 'e' && tail[0] != 'E' {
		return d, false
	}
	sign := 1
	tail = tail[1:]
	if tail != "" && (tail[0] == '-' || tail[0] == '+') {
		if tail[0] == '-' {
			sign = -1
		}
		tail = tail[1:]
	}
	en := exponent.FindString(tail)
	if en == "" {
		return d, false
	}
	n := 0
	for _, c := range strings.ReplaceAll(en, "_", "") {
		n = n*10 + int(c-'0')
		if n >= 10000 {
			break
		}
	}
	d.Point += n * sign
	return d, len(en) == len(tail)
}

func expected(row fixture) string {
	zero := row.Start
	if zero.Digits == "" {
		zero.Digits = "1"
	}
	left := scale(zero, row.Short)
	right := scale(row.Start, -row.Short)
	set, ok := parse(row.Start, row.Input)
	comp := strings.Compare(row.Left[:min(len(row.Left), len(row.Right))], row.Right) < 0
	return fmt.Sprintf("%t|%s|%s|%s|%t:%s", comp, left, right, shift(row.Start, row.Distance), ok, set)
}

func main() {
	var rows []fixture
	var starts = []decimal{{}, {Point: 1, Negative: true, Truncated: true}, {Digits: "1", Point: 1}, {Digits: "2", Point: 1}, {Digits: "9", Point: 3},
		{Digits: "499999999999999999", Point: 0, Truncated: true}, {Digits: "125", Point: 0}, {Digits: "9999999999", Point: -11, Negative: true}}
	forms := []string{"", "+", "-", "_", ".", "._.", "1.2.3", "1.ar", "01", "00.0001", "00.000", "0_00", "3e9", "-3E-9",
		"1e-", "1e__2", "1e2__", "1e9999999999999999", "1e-00000001", "1e10000tail", "1e1*2", "\xff", "5\xff9", "000x", "-.5", "+0e-3"}
	for i, d := range starts {
		for k := -150; k <= 150; k++ {
			rows = append(rows, fixture{Start: d, Distance: k, Short: (k + 150) % (strconv.IntSize - 3),
				Left: forms[i], Right: forms[(k+150)%len(forms)], Input: forms[(k+150)%len(forms)]})
		}
	}
	for i := range 256 {
		for j := range 16 {
			d := starts[(i+j)%len(starts)]
			rows = append(rows, fixture{Start: d, Distance: i%17 - 8, Short: j, Left: string([]byte{byte(i), byte(j * 16)}),
				Right: string([]byte{byte(j * 16), byte(i)}), Input: "1." + string([]byte{byte(i), byte(j * 16)}) + "e-2"})
		}
	}
	for _, count := range []int{797, 798, 799, 800} {
		for _, tail := range []string{"1", "2", "8", "9"} {
			d := decimal{Digits: strings.Repeat("9", count-1) + tail, Point: 400}
			for _, k := range []int{0, 1, 3, 13, 27, 28, 32, 59, 60, 61, 121} {
				for _, s := range []string{"0", "-012e05", "00.9", "88.00", "+999e-3", "\x00"} {
					rows = append(rows, fixture{Start: d, Distance: (k + 1) * (len(s)%3 - 1), Short: k % (strconv.IntSize - 3), Left: tail, Right: tail + "0",
						Input: s})
				}
			}
		}
	}
	for _, s := range []string{strings.Repeat("9", 801), strings.Repeat("9", 799) + "00001", "0." + strings.Repeat("0", 802) + "1", "1e+0000_000"} {
		rows = append(rows, fixture{Input: s})
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			digits := make([]byte, random.Intn(27))
			for j := range digits {
				digits[j] = "0123456789"[random.Intn(10)]
			}
			chosen := strings.Trim(string(digits), "0")
			if i%4 == 0 {
				chosen = ""
			}
			d := decimal{Digits: chosen, Point: random.Intn(81) - 40, Negative: i%2 == 0, Truncated: i%5 == 0}
			input := make([]byte, random.Intn(23))
			const alphabet = "0123456789Ee-.+__\x00\xff"
			for j := range input {
				input[j] = alphabet[random.Intn(len(alphabet))]
			}
			if i%3 == 0 {
				input = fmt.Appendf(input[:0], "%d.%dE%+d", random.Uint64(), random.Uint64(), random.Intn(700)-350)
			}
			cut := len(input) / 2
			rows = append(rows, fixture{Start: d, Distance: random.Intn(301) - 150, Short: random.Intn(strconv.IntSize - 3),
				Left: string(input[:cut]), Right: string(input[cut:]), Input: string(input)})
		}
	}
	var input bytes.Buffer
	asInt := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		d := r.Start
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", strconv.IntSize, r.Distance, r.Short, d.Point, asInt(d.Negative), asInt(d.Truncated),
			len(d.Digits), len(r.Left), len(r.Right))
		s := d.Digits + r.Left + r.Right + r.Input
		for i := range len(s) {
			fmt.Fprint(&input, " ", s[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-decimal-scale")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-decimal-scale", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_DECIMAL_SCALE", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanDecimalScale",
		"difftest/internal/strconv/decimal-scale/testdata/export_test.go",
		"difftest/internal/strconv/decimal-scale/testdata/decimal_scale_test.go"))
	fmt.Printf("%d decimal scaling cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
