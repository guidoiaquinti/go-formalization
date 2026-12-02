package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakeUintArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_UINT_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Flags           [5]int
		Bits            int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2304 {
		t.Fatalf("got %d cases, want 2304", len(rows))
	}
	for _, row := range rows {
		typ := map[int]reflect.Type{8: reflect.TypeFor[uint8](), 16: reflect.TypeFor[uint16](),
			32: reflect.TypeFor[uint32](), 64: reflect.TypeFor[uint64]()}[row.Bits]
		a := makeUintArshaler(typ)
		configure := func(options jsontext.Options) *jsonopts.Struct {
			opts := options.(*jsonopts.Struct)
			for i, flag := range []jsonflags.Bools{jsonflags.StringTag, jsonflags.StringifyNumbers, jsonflags.StringifyWithLegacySemantics,
				jsonflags.MergeWithLegacySemantics, jsonflags.FormatTag} {
				if row.Flags[i] == 1 {
					opts.Flags.Set(flag | 1)
				}
			}
			opts.Format = "unsupported"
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
			case se.Err != nil && se.Err.Error() == `invalid format flag "unsupported"`:
				return "format"
			default:
				return "type"
			}
		}
		var out bytes.Buffer
		e := jsontext.NewEncoder(&out)
		va := addressableValue{reflect.New(typ).Elem(), false}
		va.SetUint(7)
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
		if got := fmt.Sprintf("%s|%d|%s", output, va.Uint(), status); got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeUintArshaler cases passed", len(rows))
}
