package jsontext

import (
	"bytes"
	"encoding/gob"
	"errors"
	"os"
	"testing"
)

func TestGoLeanEncoderAppendRaw(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ENCODER_APPEND_RAW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var fixtures []struct {
		Space, String, Safe, Fail bool
		Body, Expected            string
	}
	if err := gob.NewDecoder(f).Decode(&fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatal("missing fixtures")
	}
	sentinel := errors.New("callback")
	for _, r := range fixtures {
		var out bytes.Buffer
		e := &NewEncoder(&out, SpaceAfterComma(r.Space)).s
		if err := e.WriteToken(BeginArray); err != nil {
			t.Fatal(err)
		}
		if err := e.WriteToken(Null); err != nil {
			t.Fatal(err)
		}
		kind := Kind('0')
		if r.String {
			kind = '"'
		}
		calls := 0
		err := e.AppendRaw(kind, r.Safe, func(buf []byte) ([]byte, error) {
			calls++
			want := "[null,"
			if r.Space {
				want += " "
			}
			if r.String {
				want += "\""
			}
			if string(buf) != want {
				t.Fatalf("fixture %+v: callback prefix %q, want %q", r, buf, want)
			}
			buf = append(buf, r.Body...)
			if r.Fail {
				return buf, sentinel
			}
			return buf, nil
		})
		expected := r.Expected
		if r.Fail {
			if err != sentinel {
				t.Fatalf("fixture %+v: callback error changed: %v", r, err)
			}
			expected = "[null"
		} else if err != nil {
			t.Fatalf("fixture %+v: %v", r, err)
		}
		if err := e.WriteToken(EndArray); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != expected+"]\n" || calls != 1 {
			t.Fatalf("fixture %+v: output %q, calls %d", r, got, calls)
		}
	}
}
