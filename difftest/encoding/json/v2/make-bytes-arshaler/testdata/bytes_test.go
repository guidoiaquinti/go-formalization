package json

import (
	"encoding/base64"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMakeBytesArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_BYTES_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Fixed           bool
		Mask            int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 128 {
		t.Fatalf("got %d cases, want 128", len(rows))
	}
	for _, row := range rows {
		slice, array := []byte{7, 8}, [2]byte{7, 8}
		value := reflect.ValueOf(&slice).Elem()
		if row.Fixed {
			value = reflect.ValueOf(&array).Elem()
		}
		typ := value.Type()
		var fallback *arshaler
		if row.Fixed {
			fallback = makeArrayArshaler(typ)
		} else {
			fallback = makeSliceArshaler(typ)
		}
		codec := makeBytesArshaler(typ, fallback)
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := dec.Options().(*jsonopts.Struct)
		for index, flag := range []jsonflags.Bools{jsonflags.MergeWithLegacySemantics,
			jsonflags.UnmarshalArrayFromAnyLength, jsonflags.ParseBytesWithLooseRFC4648} {
			if row.Mask>>index&1 != 0 {
				opts.Flags.Set(flag | 1)
			}
		}
		err := codec.unmarshal(dec, addressableValue{value, false}, opts)
		status := "ok"
		if err != nil {
			var semantic *SemanticError
			var corrupt base64.CorruptInputError
			if !errors.As(err, &semantic) || semantic.GoType != typ {
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
			switch {
			case semantic.Err == nil:
				status = "type"
			case errors.As(err, &corrupt):
				status = "alphabet"
			case strings.HasPrefix(semantic.Err.Error(), "illegal character"):
				status = "newline"
			case strings.HasPrefix(semantic.Err.Error(), "decoded length of"):
				status = "length"
			default:
				t.Fatalf("row %+v: unexpected cause: %v", row, semantic.Err)
			}
		}
		payload := "nil"
		if row.Fixed || !value.IsNil() {
			fields := make([]string, value.Len())
			for i := range fields {
				fields[i] = strconv.FormatUint(value.Index(i).Uint(), 10)
			}
			payload = "[" + strings.Join(fields, ",") + "]"
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeBytesArshaler cases passed", len(rows))
}
