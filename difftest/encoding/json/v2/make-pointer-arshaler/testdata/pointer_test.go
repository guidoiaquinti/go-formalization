package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakePointerArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_POINTER_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input    string
		Existing bool
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10 {
		t.Fatalf("got %d cases, want 10", len(rows))
	}
	for _, row := range rows {
		initial := true
		var target *bool
		if row.Existing {
			target = &initial
		}
		v := addressableValue{reflect.ValueOf(&target).Elem(), false}
		codec := makePointerArshaler(v.Type())
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		if err := codec.marshal(enc, v, enc.Options().(*jsonopts.Struct)); err != nil {
			t.Fatalf("row %+v: marshal failed: %v", row, err)
		}
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		err := codec.unmarshal(dec, v, dec.Options().(*jsonopts.Struct))
		diagnostic := "ok"
		var semantic *SemanticError
		switch {
		case err == nil:
		case errors.Is(err, io.ErrUnexpectedEOF):
			diagnostic = "unexpected-eof"
		case errors.As(err, &semantic) && semantic.GoType == reflect.TypeFor[bool]():
			diagnostic = "type"
		default:
			t.Fatalf("row %+v: unexpected error: %v", row, err)
		}
		value, identity := "nil", "nil"
		if target != nil {
			value = strconv.FormatBool(*target)
			if target == &initial {
				identity = "same"
			} else {
				identity = "new"
			}
		}
		got := strings.TrimSuffix(out.String(), "\n") + "|" + value + "|" + identity + "|" + diagnostic
		if got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makePointerArshaler cases passed", len(rows))
}
