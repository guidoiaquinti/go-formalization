package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakeFloatArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_FLOAT_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Bits, Format, Mask, Initial int
		Input, Expected             string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2640 {
		t.Fatalf("got %d cases, want 2640", len(rows))
	}
	for _, row := range rows {
		typ := reflect.TypeFor[float64]()
		if row.Bits == 32 {
			typ = reflect.TypeFor[float32]()
		}
		a := makeFloatArshaler(typ)
		configure := func(options jsontext.Options) *jsonopts.Struct {
			opts := options.(*jsonopts.Struct)
			for i, flag := range []jsonflags.Bools{jsonflags.StringifyNumbers,
				jsonflags.StringifyWithLegacySemantics, jsonflags.MergeWithLegacySemantics} {
				if row.Mask>>i&1 != 0 {
					opts.Flags.Set(flag | 1)
				}
			}
			if row.Format != 0 {
				opts.Flags.Set(jsonflags.FormatTag | 1)
				opts.Format = []string{"", "nonfinite", "unsupported"}[row.Format]
			}
			return opts
		}
		classify := func(err error) string {
			if err == nil {
				return "ok"
			}
			var se *SemanticError
			if !errors.As(err, &se) || se.GoType != typ {
				t.Fatalf("row %+v: unexpected error %v", row, err)
			}
			switch {
			case errors.Is(err, strconv.ErrRange):
				return "range"
			case errors.Is(err, strconv.ErrSyntax):
				return "syntax"
			case se.Err != nil && strings.HasPrefix(se.Err.Error(), "unsupported value:"):
				return "nonfinite"
			case se.Err != nil && se.Err.Error() == `invalid format flag "unsupported"`:
				return "format"
			default:
				return "type"
			}
		}
		var out bytes.Buffer
		e := jsontext.NewEncoder(&out)
		va := addressableValue{reflect.New(typ).Elem(), false}
		va.SetFloat([]float64{1.25, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1)}[row.Initial])
		status := classify(a.marshal(e, va, configure(e.Options())))
		output := strings.TrimSuffix(out.String(), "\n")
		if status != "ok" {
			if out.Len() != 0 || e.OutputOffset() != 0 {
				t.Fatalf("row %+v: marshal error changed output", row)
			}
			output = status
		}
		d := jsontext.NewDecoder(strings.NewReader(row.Input))
		status = classify(a.unmarshal(d, va, configure(d.Options())))
		if got := fmt.Sprintf("%s|%g|%s", output, va.Float(), status); got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeFloatArshaler cases passed", len(rows))
}
