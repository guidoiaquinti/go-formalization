package strconv_test

import (
	"encoding/gob"
	"fmt"
	inner "internal/strconv"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanFloatFormatFixture struct {
	Raw, Imag, FixedMantissa, ShortMantissa                               uint64
	Raw32                                                                 uint32
	Format, FixedFormat                                                   byte
	Precision, Width, ComplexWidth, FixedExp, N, FixedPrecision, ShortExp int
	Narrow                                                                bool
	Dst, Want                                                             string
}

func goLeanNumericWire(data []byte) string {
	fields := make([]string, len(data))
	for i, v := range data {
		fields[i] = strconv.Itoa(int(v))
	}
	return strings.Join(fields, ",")
}
func goLeanCanonical(d uint64, p int) string {
	if d == 0 {
		return "0,0"
	}
	for d%10 == 0 {
		d, p = d/10, p+1
	}
	return fmt.Sprintf("%d,%d", d, p)
}

func goLeanNumericCatch(call func() []byte) (result string) {
	defer func() {
		if e := recover(); e != nil {
			switch e {
			case "strconv: illegal AppendFloat bitSize", "strconv: illegal FormatFloat bitSize", "invalid bitSize":
				result = "panic:" + e.(string)
			default:
				panic(e)
			}
		}
	}()
	return goLeanNumericWire(call())
}

func TestGoLeanFloatFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_FLOAT_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var r goLeanFloatFormatFixture
		if e := dec.Decode(&r); e != nil {
			if e != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, e)
			}
			break
		}
		d, p := inner.GoLeanFixedWidthFloat(r.FixedMantissa, r.FixedExp, r.N, r.FixedPrecision, r.FixedFormat)
		if r.FixedFormat == 'g' {
			d0, p0 := inner.GoLeanFixedWidthFloat(r.FixedMantissa, r.FixedExp, r.N, 0, 'g')
			if d != d0 || p != p0 {
				t.Fatalf("row %d: general-mode coefficient changed with fraction precision", n)
			}
		}
		short, se := inner.GoLeanShortFloat(r.ShortMantissa, r.ShortExp, r.Narrow)
		a := math.Float64frombits(r.Raw)
		b := math.Float32frombits(r.Raw32)
		f, prec, w := r.Format, r.Precision, r.Width
		c := complex(a, math.Float64frombits(r.Imag))
		cw := r.ComplexWidth
		got := strings.Join([]string{
			goLeanCanonical(d, p), goLeanCanonical(short, se),
			goLeanNumericWire(inner.GoLeanFtoa32([]byte(r.Dst), b, f, prec)),
			goLeanNumericWire(inner.GoLeanFtoa64([]byte(r.Dst), a, f, prec)),
			goLeanNumericCatch(func() []byte { return inner.AppendFloat([]byte(r.Dst), a, f, prec, w) }),
			goLeanNumericCatch(func() []byte { return []byte(inner.FormatFloat(a, f, prec, w)) }),
			goLeanNumericCatch(func() []byte { return strconv.AppendFloat([]byte(r.Dst), a, f, prec, w) }),
			goLeanNumericCatch(func() []byte { return []byte(strconv.FormatFloat(a, f, prec, w)) }),
			goLeanNumericCatch(func() []byte { return inner.AppendComplex([]byte(r.Dst), c, f, prec, cw) }),
			goLeanNumericCatch(func() []byte { return []byte(inner.FormatComplex(c, f, prec, cw)) }),
			goLeanNumericCatch(func() []byte { return []byte(strconv.FormatComplex(c, f, prec, cw)) }),
		}, "|")
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
	}
}
