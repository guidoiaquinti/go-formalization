package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type leanFallbackName string

func TestGoLeanUnmarshalEmbeddedFallbackNext(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNMARSHAL_EMBEDDED_FALLBACK_NEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, State     int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 21 {
		t.Fatalf("got %d cases, want 21", len(rows))
	}
	rawInputs := []string{"", "", "{} \t", "{\"z\":7} \t", "[] \t", `{"z":7,}`}
	for _, row := range rows {
		var target struct {
			Raw *jsontext.Value
			Map map[leanFallbackName]int
		}
		field := structField{}
		if row.Kind == 1 {
			field.index0 = 1
			field.fncs = makeIntArshaler(reflect.TypeFor[int]())
			if row.State != 0 {
				target.Map = map[leanFallbackName]int{"z": 8}
				if row.State == 2 {
					target.Map["a"] = 7
				}
			}
		} else if row.State != 0 {
			raw := jsontext.Value(rawInputs[row.State])
			target.Raw = &raw
		}
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		err := unmarshalEmbeddedFallbackNext(dec, addressableValue{reflect.ValueOf(&target).Elem(), false},
			dec.Options().(*jsonopts.Struct), &field, []byte(`"\u0061"`), []byte("a"))
		status := "ok"
		if err != nil {
			var syntax *jsontext.SyntacticError
			var semantic *SemanticError
			switch {
			case errors.Is(err, errRawEmbedNotObject):
				status = "object"
			case errors.As(err, &syntax):
				status = "syntax"
			case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[int]():
				status = "type"
			default:
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
		}
		var payload string
		if row.Kind == 0 {
			if target.Raw == nil {
				t.Fatalf("row %+v: raw pointer was not allocated", row)
			}
			payload = string(*target.Raw)
		} else {
			var entries []string
			for _, key := range slices.Sorted(maps.Keys(target.Map)) {
				entries = append(entries, fmt.Sprintf("%s:%d", key, target.Map[key]))
			}
			payload = "{" + strings.Join(entries, ",") + "}"
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d unmarshalEmbeddedFallbackNext cases passed", len(rows))
}
