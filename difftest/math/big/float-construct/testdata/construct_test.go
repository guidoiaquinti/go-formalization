package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFloatConstruct(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_CONSTRUCT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	wire := func(x *Float) string {
		mag := "0"
		switch x.form {
		case inf:
			mag = "inf"
		case finite:
			r, _ := x.Rat(nil)
			mag = r.Abs(r).String()
		}
		return fmt.Sprintf("%s:%t:%d:%d:%d", mag, x.neg, x.prec, x.mode, x.acc)
	}
	catch := func(z *Float, op func() *Float) (got string) {
		defer func() {
			if raised := recover(); raised != nil {
				err, ok := raised.(ErrNaN)
				if !ok {
					panic(raised)
				}
				got = "panic:" + err.Error()
				if z != nil {
					got += ":" + wire(z)
				}
			}
		}()
		result := op()
		if z != nil && result != z {
			t.Fatal("constructor changed receiver identity")
		}
		return wire(result)
	}
	for row := 0; ; row++ {
		var c struct {
			Kind, Precision, Mode, Accuracy int
			Negative                        bool
			Value                           string
			Word, Binary, Requested         uint64
			Raw                             []byte
			Want                            string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Float constructor rows", row)
				return
			}
			t.Fatal(err)
		}
		initial := func() *Float {
			z := new(Float).SetPrec(uint(c.Precision)).SetMode(RoundingMode(c.Mode))
			switch c.Kind {
			case 1:
				z.SetUint64(13)
				z.SetMantExp(z, -3)
			case 2:
				z.SetInf(c.Negative)
			}
			z.neg, z.acc = c.Negative, Accuracy(c.Accuracy)
			return z
		}
		n, ok := new(Int).SetString(c.Value, 10)
		if !ok {
			t.Fatal(c.Value)
		}
		ops := []func(*Float) *Float{
			func(z *Float) *Float { return z.setBits64(c.Negative, c.Word) },
			func(z *Float) *Float { return z.SetUint64(c.Word) },
			func(z *Float) *Float { return z.SetInt64(int64(c.Word)) },
			func(z *Float) *Float { return z.SetInt(n) },
			func(z *Float) *Float { return z.SetPrec(uint(c.Requested)) },
			func(z *Float) *Float { return z.SetFloat64(math.Float64frombits(c.Binary)) },
		}
		fields := make([]string, 0, 8)
		for _, op := range ops {
			z := initial()
			fields = append(fields, catch(z, func() *Float { return op(z) }))
		}
		fields = append(fields, catch(nil, func() *Float { return NewFloat(math.Float64frombits(c.Binary)) }))
		errText := (ErrNaN{msg: string(c.Raw)}).Error()
		raw := make([]string, len(errText))
		for i := range len(errText) {
			raw[i] = strconv.Itoa(int(errText[i]))
		}
		fields = append(fields, strings.Join(raw, ","))
		if got := strings.Join(fields, "|"); got != c.Want {
			t.Fatalf("row %d %+v gave %q", row, c, got)
		}
	}
}
