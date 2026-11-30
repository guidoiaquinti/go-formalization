package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanFloatGobDecode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLOAT_GOB_DECODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Seed, Precision, Mode int
			Bytes                 []byte
			Want                  string
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		z := Float{prec: uint32(c.Precision), mode: RoundingMode(c.Mode)}
		if c.Seed != 0 {
			z = Float{mode: RoundingMode(c.Mode), prec: uint32(c.Precision), acc: Below, form: inf, neg: true, exp: 31, mant: nat{19}}
		}
		msg := ""
		func() {
			defer func() {
				if v := recover(); v != nil {
					if v != "unreachable" {
						panic(v)
					}
					msg = "panic:unreachable"
				}
			}()
			if err := z.GobDecode(c.Bytes); err != nil {
				msg = err.Error()
			}
		}()
		got := fmt.Sprintf("%d:%d:%d:%t:%d:%d:%s:%d|%s", z.mode, z.acc, z.form, z.neg, z.prec, z.exp, (&Int{abs: z.mant.norm()}).String(), len(z.mant), msg)
		if got != c.Want {
			t.Fatalf("row %d, input %x: Go %q, Lean %q", row, c.Bytes, got, c.Want)
		}
	}
}
