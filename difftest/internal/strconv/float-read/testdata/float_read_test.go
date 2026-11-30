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

type goLeanFloatReadFixture struct {
	Word                            uint64
	E, E32, E64, P32, P64, Bits, DP int
	Negative, Trunc                 bool
	Digits, Input, Want             string
	Complex                         string
	ComplexBits                     int
}

func goLeanFloatReadWire(s string) string {
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func goLeanStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case inner.ErrSyntax:
		return "syntax"
	case inner.ErrRange:
		return "range"
	default:
		panic(err)
	}
}

func TestGoLeanFloatRead(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_FLOAT_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	fmtResult := func(bits uint64, err error) string { return fmt.Sprintf("%d:%s", bits, goLeanStatus(err)) }
	prefix := func(bits uint64, n int, err error) string { return fmt.Sprintf("%d:%d:%s", bits, n, goLeanStatus(err)) }
	for i := 0; ; i++ {
		var r goLeanFloatReadFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || i == 0 {
				t.Fatalf("row %d: %v", i, err)
			}
			break
		}
		m, p, neg, trunc, hex, n, ok := inner.GoLeanReadFloat(r.Input)
		row := []string{fmt.Sprintf("%d,%d,%t,%t,%t,%d,%t", m, p, neg, trunc, hex, n, ok)}
		a, an, ae := inner.GoLeanAtOf32(r.Input)
		b, bn, be := inner.GoLeanAtOf64(r.Input)
		row = append(row, prefix(uint64(math.Float32bits(a)), an, ae), prefix(math.Float64bits(b), bn, be))
		if i%97 == 0 {
			old := inner.GoLeanSwapOptimize(false)
			wa, pan, pae := inner.GoLeanAtOf32(r.Input)
			wb, pbn, pbe := inner.GoLeanAtOf64(r.Input)
			inner.GoLeanSwapOptimize(old)
			if row[1] != prefix(uint64(math.Float32bits(wa)), pan, pae) || row[2] != prefix(math.Float64bits(wb), pbn, pbe) {
				t.Fatalf("row %d input %q: optimized and fallback mismatch", i, r.Input)
			}
		}
		pf, pn, pe := inner.GoLeanParseFloatPrefix(r.Input, r.Bits)
		plain, ple := inner.ParseFloat(r.Input, r.Bits)
		pub, pube := strconv.ParseFloat(r.Input, r.Bits)
		public := fmt.Sprintf("%d:ok", math.Float64bits(pub))
		if pube != nil {
			num, ok := pube.(*strconv.NumError)
			if !ok || num.Func != "ParseFloat" || num.Num != r.Input {
				t.Fatalf("row %d: bad wrapper %#v", i, pube)
			}
			status := ""
			switch num.Err {
			case strconv.ErrSyntax:
				status = "syntax"
			case strconv.ErrRange:
				status = "range"
			default:
				t.Fatal(num.Err)
			}
			public = fmt.Sprintf("%d:%s:%s", math.Float64bits(pub), status, goLeanFloatReadWire(r.Input))
		}
		row = append(row, prefix(math.Float64bits(pf), pn, pe), fmtResult(math.Float64bits(plain), ple), public)
		x, xok := inner.GoLeanAtOf32Exact(r.Word, r.E32, r.Negative)
		y, yok := inner.GoLeanAtOf64Exact(r.Word, r.E64, r.Negative)
		row = append(row, fmt.Sprintf("%d:%t", math.Float32bits(x), xok), fmt.Sprintf("%d:%t", math.Float64bits(y), yok))
		h32, h32e := inner.GoLeanAtOfHex(r.Word, r.E, r.Negative, r.Trunc, true)
		h64, h64e := inner.GoLeanAtOfHex(r.Word, r.E, r.Negative, r.Trunc, false)
		p32, p32e := inner.GoLeanParseFloat32(r.Word, r.P32, r.Negative)
		p64, p64e := inner.GoLeanParseFloat64(r.Word, r.P64, r.Negative)
		row = append(row, fmtResult(h32, h32e), fmtResult(h64, h64e),
			fmtResult(uint64(math.Float32bits(p32)), p32e), fmtResult(math.Float64bits(p64), p64e))
		for _, narrow := range []bool{true, false} {
			d, overflow := inner.GoLeanDecimalFloatBits(r.Digits, r.DP, r.Negative, narrow)
			var err error
			if overflow {
				err = inner.ErrRange
			}
			row = append(row, fmtResult(d, err))
		}
		c, complexErr := inner.ParseComplex(r.Complex, r.ComplexBits)
		pubC, publicErr := strconv.ParseComplex(r.Complex, r.ComplexBits)
		row = append(row, fmt.Sprintf("%d,%d,%s", math.Float64bits(real(c)), math.Float64bits(imag(c)), goLeanStatus(complexErr)))
		prefix := fmt.Sprintf("%d,%d,", math.Float64bits(real(pubC)), math.Float64bits(imag(pubC)))
		if publicErr == nil {
			row = append(row, prefix+"ok")
		} else {
			e, ok := publicErr.(*strconv.NumError)
			if !ok || e.Func != "ParseComplex" || e.Num != r.Complex {
				t.Fatalf("row %d: unexpected complex error %#v", i, publicErr)
			}
			switch e.Err {
			case strconv.ErrSyntax:
				row = append(row, prefix+"syntax:"+goLeanFloatReadWire(e.Num))
			case strconv.ErrRange:
				row = append(row, prefix+"range:"+goLeanFloatReadWire(e.Num))
			default:
				t.Fatal(e.Err)
			}
		}
		if got := strings.Join(row, "|"); got != r.Want {
			t.Fatalf("row %d %+v: Go %q", i, r, got)
		}
	}
}
