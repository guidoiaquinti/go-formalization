package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanDecimalRound(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECIMAL_ROUND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := gob.NewDecoder(bufio.NewReader(f))
	wire := func(b []byte) string {
		out := make([]string, len(b))
		for i, c := range b {
			out[i] = strconv.Itoa(int(c))
		}
		return strings.Join(out, ",")
	}
	state := func(x decimal) string {
		return fmt.Sprintf("%d:%d:%s", len(x.mant), x.exp, wire(x.mant[:cap(x.mant)]))
	}
	const sentinel = "\x00\xff"
	for row := 0; ; row++ {
		var c struct {
			Exponent, N  int
			Digits, Want string
		}
		if err := r.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned decimal window rows", row)
				return
			}
			t.Fatal(err)
		}
		build := func(s string) decimal {
			m := make([]byte, len(s)+len(sentinel))
			copy(m, s+sentinel)
			return decimal{mant: m[:len(s)], exp: c.Exponent}
		}
		m := build(c.Digits)
		should := "-"
		if 0 <= c.N && c.N < len(m.mant) {
			should = strconv.FormatBool(shouldRoundUp(&m, c.N))
		}
		out := []string{wire([]byte(m.String())), strconv.Itoa(int(m.at(c.N))), should}
		before := state(m)
		if before != state(build(c.Digits)) {
			t.Fatal("read-only observers mutated receiver")
		}
		for _, operation := range []func(*decimal, int){(*decimal).round, (*decimal).roundUp, (*decimal).roundDown} {
			x := build(c.Digits)
			operation(&x, c.N)
			out = append(out, state(x))
		}
		trimDigits := c.Digits
		if c.Exponent%2 != 0 {
			trimDigits += "00"
		}
		x := build(trimDigits)
		trim(&x)
		out = append(out, state(x))
		var b []byte
		if c.Exponent%2 != 0 {
			b = []byte(sentinel + c.Digits)
		}
		out = append(out, wire(appendZeros(b, c.N)))
		if got := strings.Join(out, "|"); got != c.Want {
			t.Fatalf("row %d %+v got %q", row, c, got)
		}
	}
}
