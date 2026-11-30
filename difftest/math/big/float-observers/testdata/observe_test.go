package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math/bits"
	"os"
	"testing"
)

func TestGoLeanFloatObservers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_OBSERVERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			Form, Sign, Exp, Acc, Mode int
			Prec                       uint32
			Lo, Hi                     uint64
			Want                       string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned Float observer rows", row)
				return
			}
			t.Fatal(err)
		}
		x := Float{prec: c.Prec, mode: RoundingMode(c.Mode), acc: Accuracy(c.Acc), form: form(c.Form), neg: c.Sign != 0, exp: int32(c.Exp)}
		if c.Form == 1 {
			x.mant = appendNativeFloatWord(x.mant, c.Lo)
			if c.Hi != 0 {
				x.mant = appendNativeFloatWord(x.mant, c.Hi)
			}
		}
		got := fmt.Sprintf("%d|%t|%t|%t|%d|%d|%d|%d|%s|%s", x.Sign(), x.Signbit(), x.IsInf(), x.IsInt(),
			x.Prec(), x.MinPrec(), x.Acc(), x.Mode(), Accuracy(c.Acc).String(), RoundingMode(c.Mode).String())
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q expected %q", row, c, got, c.Want)
		}
	}
}

func appendNativeFloatWord(out nat, w uint64) nat {
	out = append(out, Word(w))
	if bits.UintSize == 32 {
		out = append(out, Word(w>>32))
	}
	return out
}
