package strconv_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
	"unsafe"
)

type numberErrorFixture struct {
	Func, Input, Message string
	Base, Bits           int
	Want                 [4]string
}

type incomparableError []byte

func (incomparableError) Error() string { return "external" }

func numberErrorFields(e *strconv.NumError) string {
	var reason string
	switch e.Err {
	case strconv.ErrSyntax:
		reason = "syntax"
	case strconv.ErrRange:
		reason = "range"
	default:
		reason = fmt.Sprintf("x%x", e.Err.Error())
	}
	return fmt.Sprintf("x%x|x%x|%s", e.Func, e.Num, reason)
}

func TestGoLeanNumberErrors(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_NUMBER_ERRORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c numberErrorFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}

		other := incomparableError{17}
		constructors, adapters := strconv.GoLeanNumberErrors(c.Func, c.Input, c.Base, c.Bits, other)
		for i, explicit := range constructors {
			adapted, ok := adapters[i].(*strconv.NumError)
			if !ok || adapted == explicit {
				t.Fatalf("case %+v slot %d: invalid adapter result %T", c, i, adapters[i])
			}
			for _, result := range []*strconv.NumError{explicit, adapted} {
				if got := numberErrorFields(result); got != c.Want[i] {
					t.Fatalf("case %+v slot %d: Go got %q", c, i, got)
				}
				if c.Input != "" && unsafe.StringData(result.Num) == unsafe.StringData(c.Input) {
					t.Fatalf("case %+v slot %d: input was not cloned", c, i)
				}
			}
		}
		unchanged, ok := adapters[5].(incomparableError)
		if adapters[4] != nil || !ok || len(unchanged) != 1 || &unchanged[0] != &other[0] || adapters[6] != strconv.ErrSyntax {
			t.Fatalf("case %+v: untouched interface values changed", c)
		}
	}
}
