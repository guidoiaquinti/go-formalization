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
	"time"
)

type leanDurationAlias time.Duration

func TestGoLeanMakeTimeArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_TIME_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Mode      int
		Merge           bool
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 90 {
		t.Fatalf("got %d cases, want 90", len(rows))
	}
	initials := []any{time.Second, time.Unix(1, 0).UTC(), leanDurationAlias(1)}
	for _, row := range rows {
		initial := reflect.ValueOf(initials[row.Kind])
		typ := initial.Type()
		value := reflect.New(typ).Elem()
		value.Set(initial)
		fallback := &arshaler{
			marshal: func(enc *jsontext.Encoder, _ addressableValue, _ *jsonopts.Struct) error {
				return enc.WriteToken(jsontext.String("fallback"))
			},
			unmarshal: func(dec *jsontext.Decoder, value addressableValue, _ *jsonopts.Struct) error {
				if _, err := dec.ReadValue(); err != nil {
					return err
				}
				value.SetInt(77)
				return nil
			},
		}
		codec := makeTimeArshaler(fallback, typ)
		if codec != fallback {
			t.Fatalf("row %+v: constructor changed arshaler identity", row)
		}
		configure := func(options jsontext.Options) *jsonopts.Struct {
			opts := options.(*jsonopts.Struct)
			if row.Mode == 1 || row.Mode == 3 {
				opts.Flags.Set(jsonflags.FormatDurationAsNano | 1)
			}
			if row.Mode >= 2 {
				opts.Flags.Set(jsonflags.FormatTag | 1)
				opts.Format = "unix"
				if row.Kind == 0 {
					opts.Format = "sec"
				}
				if row.Mode == 4 {
					opts.Format = "unsupported"
				}
			}
			if row.Merge {
				opts.Flags.Set(jsonflags.MergeWithLegacySemantics | 1)
			}
			return opts
		}
		classify := func(err error) string {
			if err == nil {
				return "ok"
			}
			var se *SemanticError
			if !errors.As(err, &se) || se.GoType != typ {
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
			if se.Err == nil {
				return "type"
			}
			switch se.Err.Error() {
			case "no default representation":
				return "default"
			case `invalid format flag "unsupported"`:
				return "format"
			default:
				t.Fatalf("row %+v: unexpected cause: %v", row, se.Err)
				return ""
			}
		}
		va := addressableValue{value, false}
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		encoded := classify(codec.marshal(enc, va, configure(enc.Options())))
		if encoded == "ok" {
			encoded = strings.TrimSuffix(out.String(), "\n")
		} else if out.Len() != 0 {
			t.Fatalf("row %+v: marshal error emitted bytes", row)
		}
		dec := jsontext.NewDecoder(strings.NewReader(row.Input))
		status := classify(codec.unmarshal(dec, va, configure(dec.Options())))
		var payload string
		if row.Kind == 1 {
			tt := value.Interface().(time.Time)
			payload = "zero"
			if !tt.IsZero() {
				payload = strconv.FormatInt(tt.Unix(), 10)
			}
		} else {
			payload = strconv.FormatInt(value.Int(), 10)
		}
		if got := fmt.Sprintf("%t|%s|%s|%s", codec.nonDefault, encoded, payload, status); got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeTimeArshaler cases passed", len(rows))
}
