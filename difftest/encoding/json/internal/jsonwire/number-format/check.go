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
	Bits                                        uint64
	Width, Flags                                int
	Dst, Src, Wire, Public, Reformatted, Status string
	End                                         int
}

func format(dst string, value float64, width int) string {
	if width == 32 {
		value = float64(float32(value))
	}
	scientific := strconv.FormatFloat(value, 'e', -1, width)
	mantissa, exponent, exists := strings.Cut(scientific, "e")
	if !exists {
		return dst + scientific
	}
	power, err := strconv.Atoi(exponent)
	must(err)
	lower, upper := 1e-6, 1e21
	if width == 32 {
		lower, upper = float64(float32(lower)), float64(float32(upper))
	}
	magnitude := math.Abs(value)
	if magnitude != 0 && (magnitude < lower || magnitude >= upper) {
		if power < 0 {
			return dst + mantissa + "e" + strconv.Itoa(power)
		}
		return dst + scientific
	}
	sign := ""
	if strings.HasPrefix(mantissa, "-") {
		sign, mantissa = "-", mantissa[1:]
	}
	digits := strings.ReplaceAll(mantissa, ".", "")
	point := power + 1
	switch {
	case point <= 0:
		return dst + sign + "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		return dst + sign + digits + strings.Repeat("0", point-len(digits))
	default:
		return dst + sign + digits[:point] + "." + digits[point:]
	}
}

var integer = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)`)
var digits = regexp.MustCompile(`^[0-9]+`)

func scan(src string) (int, string) {
	if src == "" || src == "-" {
		return 0, "eof"
	}
	n := len(integer.FindString(src))
	if n == 0 {
		return len(src) - len(strings.TrimPrefix(src, "-")), "invalid"
	}
	if n < len(src) && src[n] == '.' {
		if n+1 == len(src) {
			return n, "eof"
		}
		fraction := digits.FindString(src[n+1:])
		if fraction == "" {
			return n + 1, "invalid"
		}
		n += 1 + len(fraction)
	}
	if n < len(src) && strings.ContainsRune("eE", rune(src[n])) {
		start := n + 1
		if start < len(src) && strings.ContainsRune("+-", rune(src[start])) {
			start++
		}
		if start == len(src) {
			return n, "eof"
		}
		exponent := digits.FindString(src[start:])
		if exponent == "" {
			return start, "invalid"
		}
		n = start + len(exponent)
	}
	return n, "ok"
}

func expect(c *fixture) {
	if c.Width == 32 || c.Width == 64 {
		c.Wire = format(c.Dst, math.Float64frombits(c.Bits), c.Width)
		c.Public = c.Wire
	} else {
		c.Wire = "strconv: illegal AppendFloat bitSize"
		c.Public = "illegal AppendFloat bit size"
	}
	c.End, c.Status = scan(c.Src)
	c.Reformatted = c.Dst
	if c.Status != "ok" {
		return
	}
	raw := c.Src[:c.End]
	floatSyntax := strings.ContainsAny(raw, ".eE")
	selected := c.Flags != 0 && raw == "-0" ||
		floatSyntax && c.Flags&2 != 0 ||
		!floatSyntax && len(raw) >= 16 && c.Flags&1 != 0
	if !selected {
		c.Reformatted += raw
		return
	}
	decimal := raw
	if index := strings.IndexAny(raw, "eE"); index >= 0 {
		exponent, err := strconv.ParseInt(raw[index+1:], 10, 32)
		if err != nil && exponent == 0 {
			log.Fatal(err)
		}
		// With at most 30 input bytes, powers beyond this range cannot
		// affect a binary64 result. Bound exact rational allocation.
		decimal = raw[:index] + "e" + strconv.FormatInt(min(1000, max(-1000, exponent)), 10)
	}
	exact, ok := new(big.Rat).SetString(decimal)
	if !ok {
		log.Fatalf("exact reference rejected %q", raw)
	}
	value, _ := exact.Float64()
	switch {
	case value == 0:
		value = 0
	case math.IsInf(value, 0):
		value = math.Copysign(math.MaxFloat64, value)
	}
	c.Reformatted = format(c.Dst, value, 64)
}

func encode(s string) string {
	var bytes []string
	for i := range len(s) {
		bytes = append(bytes, strconv.Itoa(int(s[i])))
	}
	return strings.Join(bytes, ",")
}

func expected(c fixture) string {
	wire, public := c.Wire, c.Public
	if c.Width == 32 || c.Width == 64 {
		wire, public = encode(wire), encode(public)
	}
	return fmt.Sprintf("%s|%s|%s|%d|%s", wire, public, encode(c.Reformatted), c.End, c.Status)
}

func main() {
	var cases []fixture
	for _, base := range []uint64{0, math.Float64bits(1e-6), math.Float64bits(1e21),
		math.Float64bits(float64(float32(1e-6))), math.Float64bits(float64(float32(1e21))),
		math.Float64bits(1e-9), math.Float64bits(1e-10), math.Float64bits(math.MaxFloat32),
		math.Float64bits(math.SmallestNonzeroFloat32), math.Float64bits(math.SmallestNonzeroFloat32 / 2),
		math.Float64bits(math.Inf(1)), math.Float64bits(math.NaN())} {
		for delta := -8; delta <= 8; delta++ {
			if delta < 0 && uint64(-delta) > base {
				continue
			}
			for _, sign := range []uint64{0, 1 << 63} {
				for _, width := range []int{0, 16, 32, 64, 128} {
					cases = append(cases, fixture{Bits: (base + uint64(delta)) | sign, Width: width, Dst: "p\x00", Src: "-0", Flags: 3})
				}
			}
		}
	}
	for _, src := range []string{"", "-", ".", "-.", "00", "-01", "0x10", "1.", "1e", "1e+", "1e-]", "9.\xff", "--1",
		"-0", "-0.00", "-0E+9", "-0.1e-1000", "0E-400", "999999999999999", "1000000000000000",
		"9007199254740991", "9007199254740992", "9007199254740993]", "-9007199254740993",
		"1e-6", "1e-7", "-1e-9", "-1e-10", "1000000000000000000000", "1e21", "1e400", "-1e400", "1e+003\x00"} {
		for flags := range 4 {
			for _, dst := range []string{"", "\x00", "e-00"} {
				cases = append(cases, fixture{Bits: math.Float64bits(-1e-7), Width: 64, Flags: flags, Src: src, Dst: dst})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			bits := random.Uint64()
			width := []int{32, 64}[i%2]
			if width == 32 && i%4 == 0 {
				bits = math.Float64bits(float64(math.Float32frombits(random.Uint32())))
			}
			src := strconv.FormatInt(random.Int63()-1<<62, 10)
			switch i % 4 {
			case 0:
				src += fmt.Sprintf(".%03de%+d]", random.Intn(1_000), random.Intn(900)-450)
			case 1:
				src += fmt.Sprintf("E%+d", random.Intn(1200)-600)
			case 2:
				const alphabet = "0123456789eE-+.\x00\xff, ]"
				raw := make([]byte, random.Intn(30))
				for j := range raw {
					raw[j] = alphabet[random.Intn(len(alphabet))]
				}
				src = string(raw)
			}
			dst := make([]byte, random.Intn(8))
			_, err := random.Read(dst)
			must(err)
			cases = append(cases, fixture{Bits: bits, Width: width, Flags: random.Intn(4), Src: src, Dst: string(dst)})
		}
	}

	var input bytes.Buffer
	for i := range cases {
		c := &cases[i]
		expect(c)
		fmt.Fprint(&input, c.Width, " ", c.Bits, " ", c.Flags, " ", len(c.Dst))
		raw := c.Dst + c.Src
		for j := range len(raw) {
			fmt.Fprint(&input, " ", raw[j])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonwire-number-format")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonwire-number-format", len(cases), &input) {
		c := cases[i]
		if want := expected(c); lean != want {
			log.Fatalf("case %d (%+v): Lean got %q, want %q", i, c, lean, want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_NUMBER_FORMAT", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanNumberFormat",
		"difftest/encoding/json/internal/jsonwire/number-format/testdata/number_format_test.go"))
	fmt.Printf("%d JSON number format cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
