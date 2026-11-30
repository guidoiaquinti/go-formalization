package strconv_test

import (
	"encoding/gob"
	"fmt"
	inner "internal/strconv"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type goLeanScaleFixture struct {
	U, D, H, L, M64                           uint64
	M32                                       uint32
	Shift, Delta, E32, E64, Skew, E, P, LP, S int
	Want                                      string
}

func goLeanScaleCatch(prefix string, call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			err, ok := p.(runtime.Error)
			if !ok || !strings.Contains(err.Error(), prefix) {
				panic(p)
			}
			result = "panic"
		}
	}()
	return call()
}

func TestGoLeanScaleHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_STRCONV_SCALE_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for n := 0; ; n++ {
		var row goLeanScaleFixture
		if err := dec.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		u := row.U
		f, d, h, p, c, a, m := inner.GoLeanUnrounded(u, row.Delta)
		div := goLeanScaleCatch("integer divide by zero", func() string {
			return strconv.FormatUint(inner.GoLeanUnroundedDiv(u, row.D), 10)
		})
		shift := goLeanScaleCatch("negative shift amount", func() string {
			return strconv.FormatUint(inner.GoLeanUnroundedShift(u, row.Shift), 10)
		})
		x, ex := inner.GoLeanPack32(row.M32, row.E32)
		y, ey := inner.GoLeanPack64(row.M64, row.E64)
		pre := goLeanScaleCatch("index out of range", func() string {
			hi, lo, s := inner.GoLeanPrescale(row.E, row.P, row.LP)
			return fmt.Sprintf("%d,%d,%d", hi, lo, s)
		})
		got := fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%s|%s|%d|%d,%t|%d,%t|%s|%d",
			f, d, h, p, c, a, m, div, shift, inner.GoLeanSkewed(row.Skew), x, ex, y, ey, pre,
			inner.GoLeanUscale(u, row.H, row.L, row.S))
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
