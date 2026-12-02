package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanStructMarshalProbe struct {
	N        int            `json:"n,omitempty"`
	Z        int            `json:"z,omitzero"`
	Text     string         `json:"text,omitempty"`
	Fallback map[string]int `json:",embed"`
}

func TestGoLeanMakeStructArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_STRUCT_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Dense, Fallback bool
		Mask, Custom    int
		Expected        string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 96 {
		t.Fatalf("got %d cases, want 96", len(rows))
	}
	codec := makeStructArshaler(reflect.TypeFor[leanStructMarshalProbe]())
	for _, row := range rows {
		var value leanStructMarshalProbe
		if row.Dense {
			value.N, value.Z, value.Text = 3, 4, "abc"
		}
		if row.Fallback {
			value.Fallback = map[string]int{"x": 2, "n": 9}
		}
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		opts := enc.Options().(*jsonopts.Struct)
		opts.Flags.Set(jsonflags.Deterministic | 1)
		for index, flag := range []jsonflags.Bools{jsonflags.OmitZeroStructFields,
			jsonflags.OmitEmptyWithLegacySemantics, jsonflags.AllowDuplicateNames} {
			if row.Mask>>index&1 != 0 {
				opts.Flags.Set(flag | 1)
			}
		}
		if row.Custom != 0 {
			token := []byte([]string{"", "null", `"x"`}[row.Custom])
			opts.Marshalers = MarshalFunc(func(string) ([]byte, error) { return token, nil })
		}
		err := codec.marshal(enc, addressableValue{reflect.ValueOf(&value).Elem(), false}, opts)
		status := "ok"
		if err != nil {
			if !errors.Is(err, jsontext.ErrDuplicateName) {
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
			status = "duplicate"
		}
		payload := strings.TrimSuffix(out.String()+string(export.Encoder(enc).Buf), "\n")
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d makeStructArshaler cases passed", len(rows))
}
