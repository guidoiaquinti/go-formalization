package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw, Imag, FixedMantissa, ShortMantissa                               uint64
	Raw32                                                                 uint32
	Format, FixedFormat                                                   byte
	Precision, Width, ComplexWidth, FixedExp, N, FixedPrecision, ShortExp int
	Narrow                                                                bool
	Dst, Want                                                             string
}

type decimal struct {
	word  *big.Int
	power int
}

func (d decimal) canonical() decimal {
	if d.word.Sign() == 0 {
		return decimal{new(big.Int), 0}
	}
	word := new(big.Int).Set(d.word)
	var q, rem big.Int
	ten := big.NewInt(10)
	for {
		q.QuoRem(word, ten, &rem)
		if rem.Sign() != 0 {
			return decimal{word, d.power}
		}
		word.Set(&q)
		d.power++
	}
}

var tens = func() []*big.Int {
	var table []*big.Int
	x := big.NewInt(1)
	for range 500 {
		table = append(table, new(big.Int).Set(x))
		x.Mul(x, big.NewInt(10))
	}
	return table
}()

func power10(e int) *big.Int { return tens[e] }

func ratio(m uint64, e int) *big.Rat {
	n, d := new(big.Int).SetUint64(m), big.NewInt(1)
	if e >= 0 {
		n.Lsh(n, uint(e))
	} else {
		d.Lsh(d, uint(-e))
	}
	return new(big.Rat).SetFrac(n, d)
}

func point(value *big.Rat) int {
	if value.Sign() == 0 {
		return 0
	}
	n, d := new(big.Int).Set(value.Num()), new(big.Int).Set(value.Denom())
	diff := len(n.Text(10)) - len(d.Text(10))
	if diff >= 0 {
		d.Mul(d, power10(diff))
	} else {
		n.Mul(n, power10(-diff))
	}
	if n.Cmp(d) >= 0 {
		return diff + 1
	}
	return diff
}

func nearest(n, d *big.Int) *big.Int {
	var q, r big.Int
	q.QuoRem(n, d, &r)
	cmp := r.Lsh(&r, 1).Cmp(d)
	if cmp > 0 || cmp == 0 && q.Bit(0) != 0 {
		q.Add(&q, big.NewInt(1))
	}
	return &q
}
func roundAt(value *big.Rat, power int) decimal {
	n, d := new(big.Int).Set(value.Num()), new(big.Int).Set(value.Denom())
	if power >= 0 {
		d.Mul(d, power10(power))
	} else {
		n.Mul(n, power10(-power))
	}
	return decimal{nearest(n, d), power}
}

func decimalValue(word *big.Int, p int) *big.Rat {
	n, d := new(big.Int).Set(word), big.NewInt(1)
	if p >= 0 {
		n.Mul(n, power10(p))
	} else {
		d.Set(power10(-p))
	}
	return new(big.Rat).SetFrac(n, d)
}

func shortest(value *big.Rat, narrow bool) decimal {
	if value.Sign() == 0 {
		return decimal{new(big.Int), 0}
	}
	limit := 17
	if narrow {
		limit = 9
	}
	ref64, _ := value.Float64()
	ref32, _ := value.Float32()
	same := func(r *big.Rat) bool {
		if narrow {
			v, _ := r.Float32()
			return v == ref32
		}
		v, _ := r.Float64()
		return v == ref64
	}
	pt := point(value)
	one := big.NewInt(1)
	for digits := 1; digits <= limit; digits++ {
		d := roundAt(value, pt-digits)
		if same(decimalValue(d.word, d.power)) {
			return d.canonical()
		}
		for _, adj := range []*big.Int{new(big.Int).Sub(d.word, one), new(big.Int).Add(d.word, one)} {
			if same(decimalValue(adj, d.power)) {
				return decimal{adj, d.power}.canonical()
			}
		}
	}
	log.Fatalf("failed shortest spelling for %s", value)
	return decimal{}
}

func fixed(value *big.Rat, n, prec int, format byte) decimal {
	p := point(value) - n
	if format == 'f' {
		p = max(p, -prec)
	}
	rounded := roundAt(value, p)
	if len(rounded.word.Text(10)) > n && rounded.word.Sign() != 0 {
		rounded.word.Quo(rounded.word, big.NewInt(10))
		rounded.power++
	}
	return rounded
}

type fields struct {
	m                  uint64
	width              int
	e                  int
	negative, inf, nan bool
}

func split(raw uint64, narrow bool) fields {
	fraction, exp, bias := 52, 11, 1023
	if narrow {
		fraction, exp, bias = 23, 8, 127
	}
	f := fields{width: fraction, negative: raw>>uint(fraction+exp) != 0}
	f.m = raw & (1<<fraction - 1)
	x := int(raw>>fraction) & (1<<exp - 1)
	f.inf = x == 1<<exp-1 && f.m == 0
	f.nan = x == 1<<exp-1 && f.m != 0
	if x != 0 {
		f.m |= 1 << fraction
	}
	f.e = max(x, 1) - bias - fraction
	return f
}

func hexText(f fields, format byte, prec int) string {
	exp := 0
	m := new(big.Int).SetUint64(f.m)
	den := big.NewInt(1)
	if f.m != 0 {
		top := bits.Len64(f.m) - 1
		exp = f.e + top
		den.Lsh(den, uint(top))
	}
	width := prec
	if prec < 0 {
		width = 15
	}
	m.Lsh(m, uint(width*4))
	q := nearest(m, den)
	mask := new(big.Int).Lsh(big.NewInt(1), uint(width*4))
	if q.BitLen() > width*4+1 {
		q.Rsh(q, 1)
		exp++
	}
	var leading, frac big.Int
	leading.QuoRem(q, mask, &frac)
	s := frac.Text(16)
	if width == 0 {
		s = ""
	} else {
		s = strings.Repeat("0", width-len(s)) + s
	}
	if prec < 0 {
		s = strings.TrimRight(s, "0")
	}
	if s != "" {
		s = "." + s
	}
	marker := 'p'
	if format == 'X' {
		s = strings.ToUpper(s)
		marker = 'P'
	}
	return fmt.Sprintf("0%c%d%s%c%+03d", format, leading.Uint64(), s, marker, exp)
}

func decimalRender(d decimal, format byte, prec int, short bool) string {
	d = d.canonical()
	digits := d.word.Text(10)
	nd, dp := len(digits), len(digits)+d.power
	if d.word.Sign() == 0 {
		nd, dp = 0, 0
		digits = ""
	}
	if format == 'g' || format == 'G' {
		threshold := prec
		if short {
			threshold = 6
		} else if nd >= dp {
			threshold = min(prec, nd)
		}
		if dp-1 < -4 || dp-1 >= threshold {
			prec = min(prec, nd) - 1
			if format == 'g' {
				format = 'e'
			} else {
				format = 'E'
			}
		} else {
			if prec > dp {
				prec = nd
			}
			prec = max(0, prec-dp)
			format = 'f'
		}
	}
	if format == 'e' || format == 'E' {
		exp := 0
		if nd != 0 {
			exp = dp - 1
		} else {
			digits = "0"
		}
		s := digits[:1]
		if prec > 0 {
			body := digits[1:min(len(digits), prec+1)]
			s += "." + body + strings.Repeat("0", prec-len(body))
		}
		return fmt.Sprintf("%s%c%+03d", s, format, exp)
	}
	before := "0"
	if dp > 0 {
		before = digits[:min(dp, nd)] + strings.Repeat("0", max(0, dp-nd))
	}
	if prec <= 0 {
		return before
	}
	frac := strings.Repeat("0", max(0, -dp)) + digits[min(max(dp, 0), nd):]
	frac = (frac + strings.Repeat("0", max(0, prec-len(frac))))[:prec]
	return before + "." + frac
}

func format(raw uint64, narrow bool, f byte, prec int) string {
	s := split(raw, narrow)
	sign := ""
	if s.negative {
		sign = "-"
	}
	if s.nan {
		return "NaN"
	}
	if s.inf {
		if sign == "" {
			sign = "+"
		}
		return sign + "Inf"
	}
	switch f {
	case 'b':
		return fmt.Sprintf("%s%dp%+d", sign, s.m, s.e)
	case 'x', 'X':
		return sign + hexText(s, f, prec)
	case 'e', 'E', 'f', 'g', 'G':
	default:
		return "%" + string([]byte{f})
	}
	if s.m == 0 {
		return sign + decimalRender(decimal{new(big.Int), 0}, f, prec, prec < 0)
	}
	x := ratio(s.m, s.e)
	if prec < 0 {
		d := shortest(x, narrow)
		nd := len(d.word.Text(10))
		switch f {
		case 'e', 'E':
			prec = nd - 1
		case 'f':
			prec = max(0, -d.power)
		default:
			prec = nd
		}
		return sign + decimalRender(d, f, prec, true)
	}
	if f == 'f' {
		return sign + decimalRender(roundAt(x, -prec), f, prec, false)
	}
	if f == 'e' || f == 'E' {
		return sign + decimalRender(roundAt(x, point(x)-prec-1), f, prec, false)
	}
	prec = max(1, prec)
	return sign + decimalRender(roundAt(x, point(x)-prec), f, prec, false)
}

func wire(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func expected(r fixture) string {
	fd := fixed(ratio(r.FixedMantissa, r.FixedExp), r.N, r.FixedPrecision, r.FixedFormat).canonical()
	sh := shortest(ratio(r.ShortMantissa, r.ShortExp), r.Narrow)
	x32 := wire(r.Dst + format(uint64(r.Raw32), true, r.Format, r.Precision))
	x64 := wire(r.Dst + format(r.Raw, false, r.Format, r.Precision))
	app, formatted := "panic:strconv: illegal AppendFloat bitSize", "panic:strconv: illegal FormatFloat bitSize"
	narrow := func(x uint64) uint64 { return uint64(math.Float32bits(float32(math.Float64frombits(x)))) }
	if r.Width == 32 || r.Width == 64 {
		raw := r.Raw
		if r.Width == 32 {
			raw = narrow(raw)
		}
		text := format(raw, r.Width == 32, r.Format, r.Precision)
		app, formatted = wire(r.Dst+text), wire(text)
	}
	ca, cs := "panic:invalid bitSize", "panic:invalid bitSize"
	if r.ComplexWidth == 64 || r.ComplexWidth == 128 {
		real, imag := r.Raw, r.Imag
		if r.ComplexWidth == 64 {
			real, imag = narrow(real), narrow(imag)
		}
		a, b := format(real, r.ComplexWidth == 64, r.Format, r.Precision), format(imag, r.ComplexWidth == 64, r.Format, r.Precision)
		if b[0] != '+' && b[0] != '-' {
			b = "+" + b
		}
		text := "(" + a + b + "i)"
		ca, cs = wire(r.Dst+text), wire(text)
	}
	return strings.Join([]string{fmt.Sprintf("%d,%d", fd.word, fd.power), fmt.Sprintf("%d,%d", sh.word, sh.power),
		x32, x64, app, formatted, app, formatted, ca, cs, cs}, "|")
}

func mk(raw uint64, raw32 uint32, im uint64, i int) fixture {
	fixed := split(raw, false)
	if fixed.inf || fixed.nan || fixed.m == 0 {
		fixed = split(math.Float64bits(1), false)
	}
	shift := 64 - bits.Len64(fixed.m)
	narrow := i%2 == 0
	sh := fixed
	if narrow {
		sh = split(uint64(raw32), true)
		if sh.inf || sh.nan || sh.m == 0 {
			sh = split(uint64(math.Float32bits(1)), true)
		}
	}
	shortShift := 64 - bits.Len64(sh.m)
	return fixture{Raw: raw, Imag: im, Raw32: raw32, FixedMantissa: fixed.m << shift, FixedExp: fixed.e - shift,
		ShortMantissa: sh.m << shortShift, ShortExp: sh.e - shortShift, Narrow: narrow, N: i%18 + 1, FixedPrecision: i % 22,
		FixedFormat: "fg"[i%2], Format: "bexXgGfE?"[i%9], Precision: i%42 - 2, Width: []int{32, 64, -1, 16}[i%4],
		ComplexWidth: []int{64, 128, -1, 32}[i/3%4], Dst: "\x00x\xff"}
}

func main() {
	var rows []fixture
	for i := range 2048 {
		for _, m := range []uint64{0, 1, (1 << 51) - 1, 1 << 51, (1 << 52) - 1} {
			b := uint64(i)<<52 | m
			rows = append(rows, mk(b, uint32(b^b>>32), b^(1<<63), int(m%17)+i))
		}
	}
	for i := range 256 {
		for _, m := range []uint32{0, 1, 1 << 22, (1 << 23) - 1} {
			b := uint32(i)<<23 | m
			rows = append(rows, mk(math.Float64bits(float64(math.Float32frombits(b))), b, math.Float64bits(math.NaN()), i+int(m%23)))
		}
	}
	for _, v := range []float64{0, math.Copysign(0, -1), 1, -1, 1.5, 1e-6, 1e-5, 1e20, 1e21, 9.9, 9.995,
		math.SmallestNonzeroFloat64, math.MaxFloat64, math.NaN(), math.Inf(1), math.Inf(-1)} {
		for i := range 97 {
			rows = append(rows, mk(math.Float64bits(v), math.Float32bits(float32(v)), math.Float64bits(-v), i))
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			r := mk(random.Uint64(), random.Uint32(), random.Uint64(), random.Intn(30000))
			if i%7 == 0 {
				r.Format = byte(random.Uint32())
			}
			rows = append(rows, r)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		narrow := 0
		if r.Narrow {
			narrow = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d", r.Raw, r.Raw32, r.Imag, r.Format, r.Precision, r.Width,
			r.ComplexWidth, r.FixedMantissa, r.FixedExp, r.N, r.FixedPrecision, r.FixedFormat, r.ShortMantissa, r.ShortExp, narrow)
		for i := range len(r.Dst) {
			fmt.Fprint(&input, " ", r.Dst[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-float-format")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-float-format", len(rows), &input) {
		r := rows[i]
		r.Want = expected(r)
		if lean != r.Want {
			log.Fatalf("row %d %+v: Lean %q", i, r, lean)
		}
		must(enc.Encode(r))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_FORMAT", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatFormat",
		"difftest/internal/strconv/float-format/testdata/export_test.go", "difftest/internal/strconv/float-format/testdata/float_format_test.go"))
	fmt.Printf("%d floating format cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
