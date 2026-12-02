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

type leanJSONMethod int

func (leanJSONMethod) MarshalJSON() ([]byte, error) { return []byte(`"json"`), nil }

func (value *leanJSONMethod) MarshalJSONTo(enc *jsontext.Encoder) error {
	switch *value {
	case 1:
		return errors.ErrUnsupported
	case 2:
		if err := enc.WriteToken(jsontext.String("modified")); err != nil {
			return err
		}
		return errors.ErrUnsupported
	case 3:
		return nil
	default:
		return enc.WriteToken(jsontext.String("stream"))
	}
}

type leanTextMethod int

func (leanTextMethod) MarshalText() ([]byte, error) { return []byte("text"), nil }
func (*leanTextMethod) AppendText(out []byte) ([]byte, error) {
	return append(out, "append"...), nil
}

func TestGoLeanMakeMethodArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_METHOD_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Input    int
		Legacy, Forced bool
		Expected       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 80 {
		t.Fatalf("got %d cases, want 80", len(rows))
	}
	types := []reflect.Type{reflect.TypeFor[leanJSONMethod](), reflect.TypeFor[leanTextMethod](),
		reflect.TypeFor[*leanJSONMethod](), reflect.TypeFor[Marshaler](), reflect.TypeFor[int]()}
	for _, row := range rows {
		typ := types[row.Kind]
		value := reflect.New(typ).Elem()
		if value.Kind() == reflect.Int {
			value.SetInt(int64(row.Input))
		}
		fallback := &arshaler{
			marshal: func(enc *jsontext.Encoder, _ addressableValue, _ *jsonopts.Struct) error {
				return enc.WriteToken(jsontext.String("default"))
			},
		}
		codec := makeMethodArshaler(fallback, typ)
		if codec != fallback {
			t.Fatalf("row %+v: constructor changed arshaler identity", row)
		}
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		opts := enc.Options().(*jsonopts.Struct)
		if row.Legacy {
			opts.Flags.Set(jsonflags.CallMethodsWithLegacySemantics | 1)
		}
		err := codec.marshal(enc, addressableValue{value, row.Forced}, opts)
		got := strings.TrimSuffix(out.String(), "\n")
		if err != nil {
			var semantic *SemanticError
			if !errors.As(err, &semantic) || semantic.GoType != typ {
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
			switch {
			case errors.Is(err, errUnsupportedMutation):
				got = "mutation"
			case errors.Is(err, errNonSingularValue):
				got = "singular"
			default:
				t.Fatalf("row %+v: unexpected cause: %v", row, err)
			}
		}
		if result := fmt.Sprintf("%t|%s", codec.nonDefault, got); result != row.Expected {
			t.Fatalf("row %+v: got %q", row, result)
		}
	}
	t.Logf("%d makeMethodArshaler cases passed", len(rows))
}
