package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanDecimalConvert(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECIMAL_CONVERT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := gob.NewDecoder(bufio.NewReader(f))
	wire := func(d decimal) string { return strconv.Itoa(d.exp) + ":" + string(d.mant) }
	for row := 0; ; row++ {
		var c struct {
			Mantissa, Digits, Want        string
			Shift, Exponent, Right, Spare int
		}
		if err := r.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned decimal conversion rows", row)
				return
			}
			t.Fatal(err)
		}
		n, ok := new(Int).SetString(c.Mantissa, 10)
		if !ok {
			t.Fatal(c.Mantissa)
		}
		var old []byte
		if c.Spare > 0 {
			old = make([]byte, 3, c.Spare)
			copy(old, "397")
		}
		x := decimal{mant: old, exp: c.Exponent}
		x.init(n.abs, c.Shift)
		if n.String() != c.Mantissa {
			t.Fatalf("row %d init mutated binary input", row)
		}
		var digits []byte
		if c.Digits != "" || c.Spare != 0 {
			digits = make([]byte, len(c.Digits), max(len(c.Digits), c.Spare))
			copy(digits, c.Digits)
		}
		y := decimal{mant: digits, exp: c.Exponent}
		if c.Right > int(maxShift) {
			t.Fatalf("row %d exceeds native decimal shift width", row)
		}
		rsh(&y, uint(c.Right))
		if got := fmt.Sprintf("%s|%s", wire(x), wire(y)); got != c.Want {
			t.Fatalf("row %d %+v: native got %q", row, c, got)
		}
	}
}
