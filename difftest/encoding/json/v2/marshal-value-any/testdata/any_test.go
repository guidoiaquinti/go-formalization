package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanMarshalValueAny(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MARSHAL_VALUE_ANY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Custom, NilAsNull int
		Expected                string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 52 {
		t.Fatalf("got %d cases, want 52", len(rows))
	}
	inputs := []any{nil, false, true, `a"b`, 1.5, math.NaN(), math.Inf(1),
		map[string]any{}, map[string]any(nil), []any{}, []any(nil), 17, complex(1, 2)}
	for _, row := range rows {
		input := inputs[row.Kind]
		var out bytes.Buffer
		e := jsontext.NewEncoder(&out)
		opts := e.Options().(*jsonopts.Struct)
		if row.NilAsNull == 1 {
			opts.Flags.Set(jsonflags.FormatNilMapAsNull | jsonflags.FormatNilSliceAsNull | 1)
		}
		calls := 0
		if row.Custom == 1 {
			opts.Marshalers = MarshalToFunc(func(e *jsontext.Encoder, seen any) error {
				ptr := reflect.ValueOf(seen)
				if ptr.Kind() != reflect.Pointer || ptr.Elem().Type() != reflect.TypeOf(input) {
					t.Fatalf("row %+v: wrong callback argument %T", row, seen)
				}
				calls++
				return e.WriteToken(jsontext.String("custom"))
			})
		}
		err := marshalValueAny(e, input, opts)
		output := strings.TrimSuffix(out.String(), "\n")
		if err != nil {
			se, ok := err.(*SemanticError)
			if !ok || se.GoType != reflect.TypeOf(input) || out.Len() != 0 {
				t.Fatalf("row %+v: output %q, error %v", row, out.String(), err)
			}
			output = "type"
		}
		if got := fmt.Sprintf("%t|%s", calls == 1, output); got != row.Expected || calls > 1 {
			t.Fatalf("row %+v: got %q with %d calls", row, got, calls)
		}
	}
	t.Logf("%d marshalValueAny cases passed", len(rows))
}
