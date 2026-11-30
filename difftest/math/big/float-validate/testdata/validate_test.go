package big

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanFloatValidate(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_VALIDATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	validatePanic := func(x *Float) (message string) {
		defer func() {
			if fault := recover(); fault != nil {
				message = fault.(string)
			}
		}()
		x.validate()
		return ""
	}
	for i := 0; ; i++ {
		var c struct {
			Form, Precision, Words, Negative int
			Exponent                         int32
			Mantissa, Want                   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Float validation rows", i)
				return
			}
			t.Fatal(err)
		}
		m, ok := new(Int).SetString(c.Mantissa, 10)
		if !ok || len(m.abs) != c.Words {
			t.Fatalf("invalid test mantissa: %q", c.Mantissa)
		}
		x := &Float{form: form(c.Form), prec: uint32(c.Precision), neg: c.Negative != 0,
			exp: c.Exponent, mant: m.abs}
		message := validatePanic(x)
		if i == 0 && validatePanic(nil) != message {
			t.Fatal("production validation of nil has different panic")
		}
		if got := x.validate0() + "|" + message; got != c.Want {
			t.Fatalf("row %d %+v: Go %q", i, c, got)
		}
	}
}
