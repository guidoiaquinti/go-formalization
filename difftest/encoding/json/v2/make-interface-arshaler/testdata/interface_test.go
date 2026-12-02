package json

import (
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

func TestGoLeanMakeInterfaceArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_INTERFACE_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		State          int
		Input          string
		Legacy, Custom bool
		Expected       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 31 {
		t.Fatalf("got %d cases, want 31", len(rows))
	}
	codec := makeInterfaceArshaler(reflect.TypeFor[any]())
	customError := errors.New("custom decoder error")
	for _, row := range rows {
		number := 7
		inner := &number
		outer := &inner
		var target any = []any{nil, 7, &number, outer, (*int)(nil)}[row.State]
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		if row.Legacy {
			opts.Flags.Set(jsonflags.MergeWithLegacySemantics | 1)
		}
		if row.Custom {
			opts.Unmarshalers = UnmarshalFromFunc(func(dec *jsontext.Decoder, dst *int) error {
				if _, err := dec.ReadValue(); err != nil {
					return err
				}
				*dst = 42
				return customError
			})
		}
		err := codec.unmarshal(dec, addressableValue{reflect.ValueOf(&target).Elem(), false}, opts)
		status := "ok"
		if err != nil {
			var semantic *SemanticError
			switch {
			case errors.Is(err, customError):
				status = "custom"
			case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[int]():
				status = "type"
			default:
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
		}
		var payload string
		switch v := target.(type) {
		case nil:
			payload = "nil"
		case *int:
			payload = "*int:nil"
			if v != nil {
				payload = fmt.Sprintf("*int:%d", *v)
			}
		case **int:
			payload = "**int:nil"
			if v != outer {
				t.Fatalf("row %+v: outer pointer changed", row)
			}
			if *v != nil {
				payload = fmt.Sprintf("**int:%d", **v)
			}
		default:
			payload = fmt.Sprintf("%T:%v", target, target)
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeInterfaceArshaler cases passed", len(rows))
}
