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
	"strings"
	"testing"
)

func TestGoLeanMakeInvalidArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_INVALID_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Type, Legacy    int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 24 {
		t.Fatalf("got %d cases, want 24", len(rows))
	}
	values := []any{func() {}, make(chan int), complex(1, 2)}
	for _, row := range rows {
		initial := reflect.ValueOf(values[row.Type])
		value := reflect.New(initial.Type()).Elem()
		value.Set(initial)
		va := addressableValue{value, false}
		a := makeInvalidArshaler(initial.Type())
		matches := func(err error, action string) *SemanticError {
			t.Helper()
			semantic, ok := err.(*SemanticError)
			if !ok || semantic.action != action || semantic.GoType != initial.Type() || semantic.Err != nil {
				t.Fatalf("row %+v: incorrect %s error %v", row, action, err)
			}
			return semantic
		}

		var out bytes.Buffer
		e := jsontext.NewEncoder(&out)
		err := a.marshal(e, va, e.Options().(*jsonopts.Struct))
		semantic := matches(err, "marshal")
		if out.Len() != 0 || e.OutputOffset() != 0 || semantic.ByteOffset != 0 {
			t.Fatalf("row %+v: marshal committed output or reported wrong offset", row)
		}

		d := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := d.Options().(*jsonopts.Struct)
		if row.Legacy == 1 {
			opts.Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		err = a.unmarshal(d, va, opts)
		result := "ok"
		var syntax *jsontext.SyntacticError
		switch {
		case err == nil:
		case errors.As(err, &syntax):
			result = "syntax"
		default:
			semantic := matches(err, "unmarshal")
			result = "before"
			expectedOffset, expectedKind := int64(1), byte(0)
			if row.Legacy == 1 {
				result, expectedKind = "after", row.Input[1]
				expectedOffset = int64(len(row.Input))
				if expectedKind == '[' {
					expectedOffset = 2
				}
			}
			if semantic.ByteOffset != expectedOffset || byte(semantic.JSONKind) != expectedKind {
				t.Fatalf("row %+v: offset %d and kind %v", row, semantic.ByteOffset, semantic.JSONKind)
			}
		}
		unchanged := false
		switch value.Kind() {
		case reflect.Func, reflect.Chan:
			unchanged = value.Pointer() == initial.Pointer()
		case reflect.Complex128:
			unchanged = value.Complex() == initial.Complex()
		}
		if got := fmt.Sprintf("before|%s|%d", result, d.InputOffset()); got != row.Expected || !unchanged {
			t.Fatalf("row %+v: got %q, destination unchanged: %t", row, got, unchanged)
		}
	}
	t.Logf("%d makeInvalidArshaler cases passed", len(rows))
}
