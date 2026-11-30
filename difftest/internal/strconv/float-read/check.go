package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word                            uint64
	E, E32, E64, P32, P64, Bits, DP int
	Negative, Trunc                 bool
	Digits, Input, Want             string
	Complex                         string
	ComplexBits                     int
}

type readResult struct {
	mantissa                 uint64
	exponent                 int
	negative, truncated, hex bool
	consumed                 int
	ok                       bool
}
type result struct {
	bits   uint64
	status string
}

func (r result) String() string      { return fmt.Sprintf("%d:%s", r.bits, r.status) }
func (r result) prefix(n int) string { return fmt.Sprintf("%d:%d:%s", r.bits, n, r.status) }

var decimalPattern = regexp.MustCompile("^[0-9_]*(?:[.][0-9_]*)?")
var hexPattern = regexp.MustCompile("^[0-9a-fA-F_]*(?:[.][0-9a-fA-F_]*)?")
var exponentPattern = regexp.MustCompile("^[0-9][0-9_]*")

func signed(s string) (string, int, bool) {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		return s[1:], 1, s[0] == '-'
	}
	return s, 0, false
}

func separators(s string) bool {
	s, _, _ = signed(s)
	hex := strings.HasPrefix(strings.ToLower(s), "0x")
	digit := func(b byte) bool {
		return b >= '0' && b <= '9' || hex && strings.ContainsRune("abcdefABCDEF", rune(b))
	}
	for i := range len(s) {
		if s[i] != '_' {
			continue
		}
		if i == 0 || i+1 == len(s) || !digit(s[i+1]) || (!digit(s[i-1]) && !(hex && i == 2)) {
			return false
		}
	}
	return true
}

func read(s string) readResult {
	body, used, negative := signed(s)
	base, maxDigits, expByte, unit := 10, 19, byte('e'), 1
	pattern := decimalPattern
	hex := len(body) > 2 && strings.EqualFold(body[:2], "0x")
	if hex {
		base, maxDigits, expByte, unit = 16, 16, 'p', 4
		pattern = hexPattern
		body = body[2:]
		used += 2
	}
	head := pattern.FindString(body)
	out := readResult{negative: negative, hex: hex, consumed: used + len(head)}
	before, after, hasDot := strings.Cut(head, ".")
	left, right := strings.ReplaceAll(before, "_", ""), strings.ReplaceAll(after, "_", "")
	all := left + right
	if all == "" {
		return out
	}
	digits := strings.TrimLeft(all, "0")
	point := len(digits)
	if hasDot {
		point = len(left) - (len(all) - len(digits))
	}
	kept := min(len(digits), maxDigits)
	if kept > 0 {
		found, err := strconv.ParseUint(digits[:kept], base, 64)
		must(err)
		out.mantissa = found
		out.truncated = strings.TrimRight(digits[kept:], "0") != ""
	}
	tail := body[len(head):]
	exp := 0
	if tail != "" && tail[0]|32 == expByte {
		next, signLen, negExp := signed(tail[1:])
		out.consumed += 1 + signLen
		number := exponentPattern.FindString(next)
		if number == "" {
			return out
		}
		out.consumed += len(number)
		for _, b := range strings.ReplaceAll(number, "_", "") {
			exp = 10*exp + int(b-'0')
			if exp >= 10000 {
				break
			}
		}
		if negExp {
			exp = -exp
		}
	} else if hex {
		return out
	}
	if out.mantissa != 0 {
		out.exponent = (point-kept)*unit + exp
	}
	out.ok = separators(s[:out.consumed])
	return out
}

func pow(base, exponent int) *big.Int {
	return new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(exponent)), nil)
}

func ratio(m uint64, base, exp int, tail bool) *big.Rat {
	num := new(big.Int).SetUint64(m)
	den := big.NewInt(1)
	if tail {
		den.Lsh(den, 64)
		num.Mul(num, den).Add(num, big.NewInt(1))
	}
	if exp >= 0 {
		num.Mul(num, pow(base, exp))
	} else {
		den.Mul(den, pow(base, -exp))
	}
	return new(big.Rat).SetFrac(num, den)
}

func ieee(r *big.Rat, narrow, negative bool) result {
	status := "ok"
	if narrow {
		v, _ := r.Float32()
		if negative {
			v = -v
		}
		if math.IsInf(float64(v), 0) {
			status = "range"
		}
		return result{uint64(math.Float32bits(v)), status}
	}
	v, _ := r.Float64()
	if negative {
		v = -v
	}
	if math.IsInf(v, 0) {
		status = "range"
	}
	return result{math.Float64bits(v), status}
}

func parse(s string, lex readResult, narrow bool) (result, int) {
	body, used, neg := signed(s)
	low := strings.ToLower(body)
	if used == 0 && strings.HasPrefix(low, "nan") {
		if narrow {
			return result{uint64(math.Float32bits(float32(math.NaN()))), "ok"}, 3
		}
		return result{math.Float64bits(math.NaN()), "ok"}, 3
	}
	if strings.HasPrefix(low, "inf") {
		m := 3
		if strings.HasPrefix(low, "infinity") {
			m = 8
		}
		v := math.Inf(1)
		if neg {
			v = -v
		}
		if narrow {
			return result{uint64(math.Float32bits(float32(v))), "ok"}, used + m
		}
		return result{math.Float64bits(v), "ok"}, used + m
	}
	if !lex.ok {
		return result{0, "syntax"}, lex.consumed
	}
	lexical := strings.ReplaceAll(body[:lex.consumed-used], "_", "")
	if lex.mantissa == 0 {
		return ieee(new(big.Rat), narrow, neg), lex.consumed
	}
	base := 10
	if lex.hex {
		base = 2
	}
	tail := strings.IndexAny(lexical, "pP")
	if !lex.hex {
		tail = strings.IndexAny(lexical, "eE")
	}
	if tail >= 0 {
		exp, err := strconv.ParseInt(lexical[tail+1:], 10, 32)
		if err != nil || exp > 2000 || exp < -2000 {
			adjusted := 0
			if lexical[tail+1] != '-' {
				adjusted = 2000
			} else {
				adjusted = -2000
			}
			return ieee(ratio(1, base, adjusted, false), narrow, neg), lex.consumed
		}
	}
	number, ok := new(big.Rat).SetString(lexical)
	if !ok {
		log.Fatalf("reference cannot parse %q", lexical)
	}
	return ieee(number, narrow, neg), lex.consumed
}

func exact(word uint64, exp int, negative, narrow bool) string {
	budget, limit, mb := 15, 22, 52
	if narrow {
		budget, limit, mb = 7, 10, 23
	}
	var r result
	success := false
	switch {
	case word >= 1<<mb:
	case exp <= 0 && exp >= -limit:
		r = ieee(ratio(word, 10, exp, false), narrow, negative)
		success = true
	case exp > 0 && exp <= limit+budget:
		adjusted := ratio(word, 10, max(exp-limit, 0), false)
		if adjusted.Num().Cmp(pow(10, budget)) > 0 {
			r = ieee(adjusted, narrow, negative)
		} else {
			r = ieee(ratio(word, 10, exp, false), narrow, negative)
			success = true
		}
	default:
		r = ieee(ratio(word, 10, 0, false), narrow, negative)
	}
	return fmt.Sprintf("%d:%t", r.bits, success)
}

func byteWire(s string) string {
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func complexResult(input string, width int) (uint64, uint64, string) {
	body := input
	if len(body) >= 2 && body[0] == '(' && body[len(body)-1] == ')' {
		body = body[1 : len(body)-1]
	}
	readPart := func(input string) (result, int) {
		value, n := parse(input, read(input), width == 64)
		if width == 64 {
			value.bits = math.Float64bits(float64(math.Float32frombits(uint32(value.bits))))
		}
		return value, n
	}
	first, n := readPart(body)
	if first.status == "syntax" {
		return 0, 0, "syntax"
	}
	rest := body[n:]
	switch rest {
	case "":
		return first.bits, 0, first.status
	case "i":
		return 0, first.bits, first.status
	case "+":
		return 0, 0, "syntax"
	}
	if rest[0] == '+' {
		if rest[1] != '+' {
			rest = rest[1:]
		}
	} else if rest[0] != '-' {
		return 0, 0, "syntax"
	}
	second, n := readPart(rest)
	if second.status == "syntax" || rest[n:] != "i" {
		return 0, 0, "syntax"
	}
	err := "ok"
	if first.status == "range" || second.status == "range" {
		err = "range"
	}
	return first.bits, second.bits, err
}

func complexFixture(input string, i int) string {
	shapes := []string{"", "1", "-0", "i", "2i", "1+-2i", "1++2i", "1+NaNi", "1-NaNi", "NaN-0i",
		"(1+infi)", "(1+2i", "(NaNi)", "((1))", "1+2I", "1 +2i", "+infinity", "(-0-0i)",
		"1e400+2e900i", "1e400+4z", "0x1.8p2+0X1p-149i", "1e39i", "-1e-9999i"}
	switch i % 6 {
	case 0:
		return shapes[(i/6)%len(shapes)]
	case 1:
		return input
	case 2:
		return "(" + input + "i)"
	case 3:
		return input + "+-2i"
	case 4:
		return "-0+" + input + "i"
	default:
		return input + "-0x1.3p0i"
	}
}

func expected(f fixture) string {
	r := read(f.Input)
	read := fmt.Sprintf("%d,%d,%t,%t,%t,%d,%t", r.mantissa, r.exponent, r.negative, r.truncated, r.hex, r.consumed, r.ok)
	s, ns := parse(f.Input, r, true)
	d, nd := parse(f.Input, r, false)
	prefix, np := d, nd
	if f.Bits == 32 {
		prefix, np = result{math.Float64bits(float64(math.Float32frombits(uint32(s.bits)))), s.status}, ns
	}
	final := prefix
	if np != len(f.Input) {
		final = result{0, "syntax"}
	}
	wrapper := final.String()
	if final.status != "ok" {
		wrapper += ":" + byteWire(f.Input)
	}
	decimal := new(big.Rat)
	if f.Digits != "" {
		exact, ok := decimal.SetString(fmt.Sprintf("%se%d", f.Digits, f.DP-len(f.Digits)))
		if !ok {
			log.Fatal("bad decimal fixture")
		}
		decimal = exact
	}
	re, im, status := complexResult(f.Complex, f.ComplexBits)
	complexText := fmt.Sprintf("%d,%d,%s", re, im, status)
	publicComplex := complexText
	if status != "ok" {
		publicComplex += ":" + byteWire(f.Complex)
	}
	return strings.Join([]string{read, s.prefix(ns), d.prefix(nd), prefix.prefix(np), final.String(), wrapper,
		exact(f.Word, f.E32, f.Negative, true), exact(f.Word, f.E64, f.Negative, false),
		ieee(ratio(f.Word, 2, f.E, f.Trunc), true, f.Negative).String(), ieee(ratio(f.Word, 2, f.E, f.Trunc), false, f.Negative).String(),
		ieee(ratio(f.Word, 10, f.P32, false), true, f.Negative).String(), ieee(ratio(f.Word, 10, f.P64, false), false, f.Negative).String(),
		ieee(decimal, true, f.Negative).String(), ieee(decimal, false, f.Negative).String(), complexText, publicComplex}, "|")
}

var forms = []string{"", "-", "+", ".", "1.", "-0", "1.2e", "1.2e-", "1.2e+2foo", "0.00001", "01.0", "0_1", "2__1", "1e_1",
	"1e2__", "2e10000000000000", "-2e-1000000000000000", "0x", "0x1", "0x1p", "0x1p-", "-0X_0f.fp+2", "0x.8p+0",
	"0x0p0", "0x1p1024", "0x1.8p-1075", "-0x0.01p-2000", "0x1ffffffffffFFfEFCAA0p+0", "00x01p+0",
	"nan", "NaNx", "+nan", "Inf", "+infinity", "-.1", "+Infini", "InfinitYtail", "-infi", "42^\xff", "1.00000000000000011102230246251565404236316680908203125",
	"4.9406564584124654417656879286822137236505980e-324", "3.40282356779733661637539395458142568448e38"}

func mk(word uint64, i int, s string) fixture {
	digits := strconv.FormatUint(word, 10)
	if word == 0 || i%7 == 0 {
		digits = ""
	}
	return fixture{Word: word, E: i%2601 - 1300, E32: i%31 - 12, E64: i%70 - 24, P32: i%111 - 70, P64: i%656 - 345,
		Bits: []int{32, 64, -1}[i%3], DP: i%656 - 340, Negative: i%2 != 0, Trunc: word >= 1<<61 && i%3 == 0, Input: s, Digits: digits}
}

func main() {
	var rows []fixture
	for i := range 65536 {
		rows = append(rows, mk(uint64(i), i, string([]byte{byte(i), byte(i >> 8)})))
	}
	for i, s := range forms {
		for _, w := range []uint64{0, 1, 10, (1 << 23) - 1, 1 << 23, (1 << 52) - 1, 1 << 52, 1 << 61, 9999999999999999999} {
			for j := range 17 {
				rows = append(rows, mk(w, i+j*43, s))
			}
		}
	}
	for i := range 1000 {
		rows = append(rows, mk(9999999999999999999, i, fmt.Sprintf("0x1.fedca123456781ffffp%+d", i-650)))
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			w := random.Uint64() % 10000000000000000000
			if i%3 == 0 {
				w %= 1 << 53
			}
			s := forms[random.Intn(len(forms))]
			switch i % 6 {
			case 0:
				s = fmt.Sprintf("%d.%019de%+d", w, random.Uint64(), random.Intn(700)-350)
			case 1:
				s = fmt.Sprintf("0x%x.%016xp%+d", w, random.Uint64(), random.Intn(2300)-1150)
			case 2:
				s = fmt.Sprintf("-%d", w)
			case 3:
				s += string([]byte{byte(random.Uint32()), byte(random.Uint32())})
			}
			rows = append(rows, mk(w, random.Intn(120000), s))
		}
	}
	for i := range rows {
		rows[i].Complex = complexFixture(rows[i].Input, i)
		rows[i].ComplexBits = []int{64, 128, -1}[(i/5)%3]
	}
	var input bytes.Buffer
	asInt := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d", r.Word, r.E, asInt(r.Negative), asInt(r.Trunc), r.E32, r.E64, r.P32, r.P64, r.Bits, r.DP, len(r.Digits), len(r.Input), r.ComplexBits)
		raw := r.Digits + r.Input + r.Complex
		for i := range len(raw) {
			fmt.Fprint(&input, " ", raw[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-float-read")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-float-read", len(rows), &input) {
		r := rows[i]
		r.Want = expected(r)
		if lean != r.Want {
			log.Fatalf("row %d %+v: Lean %q", i, r, lean)
		}
		must(enc.Encode(r))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_READ", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatRead",
		"difftest/internal/strconv/float-read/testdata/export_test.go",
		"difftest/internal/strconv/float-read/testdata/float_read_test.go"))
	fmt.Printf("%d float reading cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
