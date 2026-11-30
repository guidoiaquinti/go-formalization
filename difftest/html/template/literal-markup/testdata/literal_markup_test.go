package template

import (
	"encoding/gob"
	"os"
	"strconv"
	"strings"
	"testing"
)

type literalMarkupFixture struct {
	Op, Kind, Style int
	Data            []byte
	Want            string
}

var literalTables = func() [8][]string {
	wide := make([]string, 65534)
	wide[65533], wide['A'] = "r", "aa"
	small := make([]string, 66)
	small[' '], small['A'] = "S", "T"
	return [8][]string{htmlReplacementTable, htmlNormReplacementTable, htmlNospaceReplacementTable,
		htmlNospaceNormReplacementTable, nil, wide, small, {"0"}}
}()

func typedMarkup(s string, kind int) any {
	switch kind {
	case 1:
		return CSS(s)
	case 2:
		return HTML(s)
	case 3:
		return HTMLAttr(s)
	case 4:
		return JS(s)
	case 5:
		return JSStr(s)
	case 6:
		return URL(s)
	case 7:
		return Srcset(s)
	default:
		return s
	}
}

func markupBytes(data string) string {
	cells := make([]string, 0, len(data))
	for i := range len(data) {
		cells = append(cells, strconv.Itoa(int(data[i])))
	}
	return strings.Join(cells, ",")
}

func markupRow(c literalMarkupFixture) string {
	s := string(c.Data)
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
	case 0:
		return markupBytes(htmlReplacer(s, literalTables[c.Kind], c.Style%2 == 1))
	case 1:
		return markupBytes(stripTags(s))
	case 2:
		return markupBytes(htmlNospaceEscaper(args...))
	case 3:
		return markupBytes(attrEscaper(args...))
	case 4:
		return markupBytes(rcdataEscaper(args...))
	case 5:
		return markupBytes(htmlEscaper(args...))
	default:
		return markupBytes(htmlNameFilter(args...))
	}
}

func TestGoLeanLiteralMarkup(t *testing.T) {
	for _, test := range []struct{ in, want string }{
		{`<b>&iexcl;Hi!</b> <script>ignored</script>`, `&iexcl;Hi! `},
		{`<div title="1>2">I <3 summaries</div>`, `I <3 summaries`},
		{`before<!--ignored-->after`, `beforeafter`},
		{`<textarea>a &lt; b</textarea>`, `a &lt; b`},
	} {
		if got := stripTags(test.in); got != test.want {
			t.Fatalf("stripTags(%q) == %q, want %q", test.in, got, test.want)
		}
	}
	f, err := os.Open(os.Getenv("GOLEAN_HTML_LITERAL_MARKUP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []literalMarkupFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := markupRow(c); got != c.Want {
			t.Fatalf("row %d op %d kind %d style %d data %q: Go %q, Lean %q", i, c.Op, c.Kind, c.Style, c.Data, got, c.Want)
		}
	}
	t.Logf("%d literal markup observations agree", len(cases))
}
