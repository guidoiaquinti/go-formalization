package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mantissa                                 uint64
	MantBits, Exp, XPrecision, DP, Precision int
	XFormat, Format                          byte
	Negative, Shortest                       bool
	Dst, Digits, Want                        string
}

func wire(input string) string {
	fields := make([]string, len(input))
	for i := range len(input) {
		fields[i] = strconv.Itoa(int(input[i]))
	}
	return strings.Join(fields, ",")
}

func sign(b bool) string {
	if b {
		return "-"
	}
	return ""
}

func hexText(row fixture) string {
	n := new(big.Int).SetUint64(row.Mantissa)
	e := row.Exp
	width := row.XPrecision
	if width < 0 {
		width = 15
	}
	fractionBits := uint(width * 4)
	den := big.NewInt(1)
	if row.Mantissa != 0 {
		leading := bits.Len64(row.Mantissa) - 1
		e += leading - row.MantBits
		den.Lsh(den, uint(leading))
	} else {
		e = 0
	}
	var fixed, residue big.Int
	n.Lsh(n, fractionBits)
	fixed.QuoRem(n, den, &residue)
	if row.XPrecision >= 0 && row.XPrecision < 15 {
		tie := residue.Lsh(&residue, 1).Cmp(den)
		if tie > 0 || tie == 0 && fixed.Bit(0) == 1 {
			fixed.Add(&fixed, big.NewInt(1))
		}
		if fixed.BitLen() > int(fractionBits)+1 {
			fixed.Rsh(&fixed, 1)
			e++
		}
	}
	leading := int(new(big.Int).Rsh(new(big.Int).Set(&fixed), fractionBits).Uint64())
	mask := new(big.Int).Lsh(big.NewInt(1), fractionBits)
	fixed.Mod(&fixed, mask)
	fraction := ""
	if width > 0 {
		fraction = fixed.Text(16)
		fraction = strings.Repeat("0", width-len(fraction)) + fraction
		if row.XPrecision < 0 {
			fraction = strings.TrimRight(fraction, "0")
		}
		if fraction != "" {
			fraction = "." + fraction
		}
	}
	format, letter := row.XFormat, 'p'
	if format == 'X' {
		fraction = strings.ToUpper(fraction)
		letter = 'P'
	}
	return fmt.Sprintf("%s%s0%c%d%s%c%+03d", row.Dst, sign(row.Negative), format, leading, fraction, letter, e)
}

func fixedDecimal(digits string, digitsBefore, precision int) string {
	number := new(big.Int)
	if digits != "" {
		if _, ok := number.SetString(digits, 10); !ok {
			panic("invalid fixture digits")
		}
	}
	scale := digitsBefore - len(digits) + precision
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(scale, -scale))), nil)
	if scale >= 0 {
		number.Mul(number, power)
	} else {
		number.Quo(number, power)
	}
	text := number.Text(10)
	// The raw helper preserves the requested integer window even for an
	// empty digit sequence with a synthetic positive decimal point.
	text = strings.Repeat("0", max(0, precision+max(1, digitsBefore)-len(text))) + text
	if precision == 0 {
		return text
	}
	cut := len(text) - precision
	return text[:cut] + "." + text[cut:]
}

func decimalText(row fixture) string {
	format, prec, dp := row.Format, row.Precision, row.DP
	digits, ct := row.Digits, len(row.Digits)
	var scientific bool
	switch format {
	case 'e', 'E':
		scientific = true
	case 'f':
	case 'g', 'G':
		threshold := prec
		if row.Shortest {
			threshold = 6
		} else if dp <= ct {
			threshold = min(threshold, ct)
		}
		scientific = dp < -3 || dp > threshold
		if scientific {
			prec = min(prec, ct) - 1
			if format == 'G' {
				format = 'E'
			} else {
				format = 'e'
			}
		} else if prec > dp {
			prec = ct - dp
		} else {
			prec -= dp
		}
	default:
		return row.Dst + "%" + string([]byte{format})
	}
	text := ""
	if scientific {
		e := dp - 1
		if ct == 0 {
			e = 0
		}
		text = fmt.Sprintf("%s%c%+03d", fixedDecimal(digits, 1, max(0, prec)), format, e)
	} else {
		text = fixedDecimal(digits, dp, max(0, prec))
	}
	return row.Dst + sign(row.Negative) + text
}

func expected(r fixture) string {
	binary := fmt.Sprintf("%s%s%dp%+d", r.Dst, sign(r.Negative), r.Mantissa, r.Exp)
	return strings.Join([]string{wire(binary), wire(hexText(r)), wire(decimalText(r))}, "|")
}

func draw(ordinal int, mantissa uint64) fixture {
	mb := 52
	if ordinal%2 == 0 {
		mb = 23
	}
	d := strconv.FormatUint(mantissa, 10)
	if ordinal%5 == 0 {
		d = ""
	}
	return fixture{Mantissa: mantissa & ((1 << (mb + 1)) - 1), MantBits: mb, Exp: ordinal%2601 - 1300,
		XPrecision: ordinal%29 - 4, XFormat: "xX"[ordinal%2], Format: byte(ordinal % 256), DP: ordinal%703 - 351, Precision: ordinal%28 - 4,
		Negative: ordinal%2 == 0, Shortest: ordinal%3 == 0, Digits: d, Dst: "\x00x\xff"}
}

func main() {
	var rows []fixture
	for i := range 65536 {
		r := draw(i, uint64(i))
		r.Format = "efgEG?"[i%6]
		rows = append(rows, r)
	}
	for _, m := range []uint64{0, 1, 2, 3, 1 << 22, 1 << 23, (1 << 24) - 1, 1 << 51, 1 << 52, (1 << 53) - 1} {
		for _, e := range []int{-1074, -1023, -100, -99, -1, 0, 1, 99, 100, 1000, 1023} {
			for p := -1; p <= 17; p++ {
				r := draw(p+1, m)
				r.MantBits, r.Mantissa, r.Exp, r.XPrecision = 52, m, e, p
				r.DP, r.Format, r.Precision = e%350, "efgEG"[int(m%5)], p
				rows = append(rows, r)
			}
		}
	}
	for b := range 256 {
		rows = append(rows, fixture{Format: byte(b), XFormat: 'x', MantBits: 52})
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			r := draw(random.Intn(60000), random.Uint64())
			if i%5 != 0 {
				r.Format = "efgEG"[random.Intn(5)]
			}
			rows = append(rows, r)
		}
	}
	var input bytes.Buffer
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d", r.Mantissa, r.MantBits, r.Exp, r.XPrecision, r.XFormat,
			flag(r.Negative), r.DP, r.Precision, r.Format, flag(r.Shortest), len(r.Dst))
		s := r.Dst + r.Digits
		for i := range len(s) {
			fmt.Fprint(&input, " ", s[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-float-text")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-float-text", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_TEXT", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatText",
		"difftest/internal/strconv/float-text/testdata/export_test.go",
		"difftest/internal/strconv/float-text/testdata/float_text_test.go"))
	fmt.Printf("%d float text cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
