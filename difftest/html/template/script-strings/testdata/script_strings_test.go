package template

import (
	"encoding/gob"
	"os"
	"testing"
)

type scriptStringFixture struct {
	Op, Kind, Style int
	Data            []byte
	Want            string
}

var scriptTables = func() [6][]string {
	wide := make([]string, 8234)
	wide[0], wide[65], wide[8232] = "X", "Z", "L"
	return [6][]string{jsStrReplacementTable, jsStrNormReplacementTable, jsBqStrReplacementTable,
		jsRegexpReplacementTable, nil, wide}
}()

func scriptStringRow(c scriptStringFixture) string {
	s := string(c.Data)
	if c.Op == 0 {
		return markupBytes(replace(s, scriptTables[min(5, c.Kind)]))
	}
	arg := typedMarkup(s, c.Kind)
	args := []any{arg}
	switch c.Style {
	case 1:
		args = []any{&arg}
	case 2:
		args = []any{arg, " +"}
	case 3:
		args = []any{nil, arg}
	}
	switch c.Op {
	case 1:
		return markupBytes(jsStrEscaper(args...))
	case 2:
		return markupBytes(jsTmplLitEscaper(args...))
	default:
		return markupBytes(jsRegexpEscaper(args...))
	}
}

func TestGoLeanScriptStrings(t *testing.T) {
	if got := jsStrEscaper(JSStr(`\n`)); got != `\n` {
		t.Fatalf("trusted JS string %q", got)
	}
	if got := jsRegexpEscaper(""); got != "(?:)" {
		t.Fatalf("empty regular expression %q", got)
	}
	if got := jsTmplLitEscaper("${x}"); got != `\u0024\u007bx\u007d` {
		t.Fatalf("template literal %q", got)
	}
	f, err := os.Open(os.Getenv("GOLEAN_HTML_SCRIPT_STRINGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []scriptStringFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := scriptStringRow(c); got != c.Want {
			t.Fatalf("row %d op %d kind %d style %d data %q: Go %q, Lean %q", i, c.Op, c.Kind, c.Style, c.Data, got, c.Want)
		}
	}
	t.Logf("%d JavaScript string observations agree", len(cases))
}
