package strconv_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	internal "internal/strconv"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanParseFixture struct {
	Input      string
	Base, Bits int
	Want       string
}

func goLeanBytes(input string) string {
	var fields []string
	for i := range len(input) {
		fields = append(fields, strconv.Itoa(int(input[i])))
	}
	return strings.Join(fields, ",")
}

func goLeanInner(value any, err error) string {
	var status string
	switch err {
	case nil:
		status = "ok"
	case internal.ErrSyntax:
		status = "syntax"
	case internal.ErrRange:
		status = "range"
	case internal.ErrBase:
		status = "base"
	case internal.ErrBitSize:
		status = "size"
	default:
		panic(err)
	}
	return fmt.Sprintf("%v:%s", value, status)
}

func goLeanPublic(t *testing.T, value any, err error) string {
	t.Helper()
	if err == nil {
		return fmt.Sprintf("%v:ok", value)
	}
	diagnostic, ok := err.(*strconv.NumError)
	if !ok {
		t.Fatalf("non-NumError: %T %v", err, err)
	}
	var status string
	switch {
	case errors.Is(err, strconv.ErrSyntax):
		status = "syntax"
	case errors.Is(err, strconv.ErrRange):
		status = "range"
	default:
		status = goLeanBytes(diagnostic.Err.Error())
	}
	return fmt.Sprintf("%v:%s:%s:%s:%s", value, goLeanBytes(diagnostic.Func), goLeanBytes(diagnostic.Num), status, goLeanBytes(err.Error()))
}

func TestGoLeanParseIntegers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_INTEGER_PARSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanParseFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		s, b, w := row.Input, row.Base, row.Bits
		u, ue := internal.ParseUint(s, b, w)
		i, ie := internal.ParseInt(s, b, w)
		a, ae := internal.Atoi(s)
		pu, pue := strconv.ParseUint(s, b, w)
		pi, pie := strconv.ParseInt(s, b, w)
		pa, pae := strconv.Atoi(s)
		got := strings.Join([]string{strconv.FormatBool(internal.GoLeanUnderscoreOK(s)), goLeanInner(u, ue), goLeanInner(i, ie),
			goLeanInner(a, ae), goLeanPublic(t, pu, pue), goLeanPublic(t, pi, pie), goLeanPublic(t, pa, pae)}, "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
