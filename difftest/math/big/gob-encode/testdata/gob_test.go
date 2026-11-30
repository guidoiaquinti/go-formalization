package big

import (
	"encoding/gob"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGobEncode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_GOB"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	num := func(s string) *Int {
		v, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatal(s)
		}
		return v
	}
	encode := func(v interface{ GobEncode() ([]byte, error) }) string {
		data, err := v.GobEncode()
		if err != nil {
			t.Fatal(err)
		}
		if data == nil {
			return "nil"
		}
		return hex.EncodeToString(data)
	}
	for i := 0; ; i++ {
		var c struct {
			Flags, Form, Mode, Accuracy, Precision         int
			Negative                                       bool
			Exponent                                       int32
			Int, Numerator, Denominator, Significand, Want string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned gob encoding rows", i)
				return
			}
			t.Fatal(err)
		}
		var n *Int
		if c.Flags&1 == 0 {
			n = num(c.Int)
		}
		var r *Rat
		if c.Flags&2 == 0 {
			r = new(Rat)
			if c.Flags&8 == 0 {
				r.SetFrac(num(c.Numerator), num(c.Denominator))
			}
		}
		var x *Float
		if c.Flags&4 == 0 {
			x = new(Float).SetPrec(uint(c.Precision)).SetMode(RoundingMode(c.Mode))
			if c.Form == 1 {
				x.SetInt(num(c.Significand))
				x.exp = c.Exponent
			}
			if c.Form == 2 {
				x.SetInf(c.Negative)
			}
			x.neg, x.acc = c.Negative, Accuracy(c.Accuracy)
		}
		actual := strings.Join([]string{encode(n), encode(r), encode(x)}, "|")
		if actual != c.Want {
			t.Fatalf("row %d %+v gave %q", i, c, actual)
		}
	}
}
