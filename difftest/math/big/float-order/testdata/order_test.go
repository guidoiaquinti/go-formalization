package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math/bits"
	"os"
	"testing"
)

type goLeanOrderOperand struct {
	Form, Sign, Limbs int
	Exp               int32
	High, Low         uint64
}

func TestGoLeanFloatOrder(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_ORDER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	build := func(o goLeanOrderOperand) Float {
		x := Float{form: form(o.Form), neg: o.Sign != 0, exp: o.Exp}
		if o.Form != 1 {
			return x
		}
		appendWord := func(word uint64) {
			x.mant = append(x.mant, Word(word))
			if bits.UintSize == 32 {
				x.mant = append(x.mant, Word(word>>32))
			}
		}
		if o.Limbs == 2 {
			appendWord(o.Low)
		}
		appendWord(o.High)
		x.prec = uint32(len(x.mant) * bits.UintSize)
		return x
	}
	for i := 0; ; i++ {
		var row struct {
			X, Y goLeanOrderOperand
			Want string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Go Float ordering rows", i)
				return
			}
			t.Fatal(err)
		}
		x, y := build(row.X), build(row.Y)
		unsigned := "-"
		if x.form == finite && y.form == finite {
			unsigned = fmt.Sprint(x.ucmp(&y))
		}
		if got := fmt.Sprintf("%d|%d|%d|%s", x.ord(), y.ord(), x.Cmp(&y), unsigned); got != row.Want {
			t.Fatalf("row %d %+v gave %q", i, row, got)
		}
	}
}
