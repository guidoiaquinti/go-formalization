package template

import (
	"encoding/gob"
	"errors"
	"os"
	"testing"
)

type scriptValueFixture struct {
	Mode   int
	Number int64
	Data   []byte
	Want   string
}

type scriptValueFailure string

func (f scriptValueFailure) MarshalJSON() ([]byte, error) { return nil, errors.New(string(f)) }
func (f scriptValueFailure) String() string               { return "the Stringer must not be used" }

type scriptValueRaw string

func (r scriptValueRaw) MarshalJSON() ([]byte, error) { return []byte(r), nil }
func (r scriptValueRaw) String() string               { return "the Stringer must not be used" }

type scriptValueStringer string

func (s *scriptValueStringer) String() string { return string(*s) }

func scriptValueRow(c scriptValueFixture) string {
	s := string(c.Data)
	switch c.Mode {
	case 0:
		return jsValEscaper(s)
	case 1:
		return jsValEscaper(JS(s))
	case 2:
		return jsValEscaper(JSStr(s))
	case 3:
		return jsValEscaper(c.Number)
	case 4:
		return jsValEscaper(c.Number%2 != 0)
	case 5:
		return jsValEscaper(nil)
	case 6:
		return jsValEscaper(s, " +")
	case 7:
		return jsValEscaper(scriptValueFailure(s))
	case 8:
		if c.Number%2 == 0 {
			return jsValEscaper(scriptValueRaw("true"))
		}
		return jsValEscaper(scriptValueRaw("[1,2]"))
	case 9:
		a := scriptValueStringer(s)
		return jsValEscaper(&a)
	default:
		return jsValEscaper()
	}
}

func TestGoLeanScriptValue(t *testing.T) {
	if got := jsValEscaper(123); got != " 123 " {
		t.Fatalf("number spacing %q", got)
	}
	if got := jsValEscaper("\u2028"); got != `"\u2028"` {
		t.Fatalf("line separator %q", got)
	}
	f, err := os.Open(os.Getenv("GOLEAN_HTML_SCRIPT_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []scriptValueFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := markupBytes(scriptValueRow(c)); got != c.Want {
			t.Fatalf("row %d mode %d number %d data %q: Go %q, Lean %q", i, c.Mode, c.Number, c.Data, got, c.Want)
		}
	}
	t.Logf("%d JavaScript value observations agree", len(cases))
}
