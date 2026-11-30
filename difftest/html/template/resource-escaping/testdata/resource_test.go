package template

import (
	"encoding/gob"
	"os"
	"strings"
	"testing"
)

type resourceFixture struct {
	Op, Kind, Style, Left, Right int
	Data                         []byte
	Want                         string
}

func resourceRow(c resourceFixture) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	s := string(c.Data)
	if c.Op == 0 {
		var b *strings.Builder
		if c.Style != 0 {
			b = new(strings.Builder)
			b.WriteString("C\x00")
		}
		filterSrcsetElement(s, c.Left, c.Right, b)
		return markupBytes(b.String())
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
		return markupBytes(srcsetFilterAndEscaper(args...))
	case 2:
		return markupBytes(cssEscaper(args...))
	default:
		return markupBytes(cssValueFilter(args...))
	}
}

func TestGoLeanResourceEscaping(t *testing.T) {
	if got := cssEscaper(`"a`); got != `\22 a` {
		t.Fatalf("CSS escape got %q", got)
	}
	if got := cssValueFilter(`\31 0px`); got != "10px" {
		t.Fatalf("CSS value got %q", got)
	}
	if got := srcsetFilterAndEscaper(URL("https://host/a,b c")); got != "https://host/a%2cb%20c" {
		t.Fatalf("trusted source URL got %q", got)
	}
	f, err := os.Open(os.Getenv("GOLEAN_HTML_RESOURCE_ESCAPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []resourceFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := resourceRow(c); got != c.Want {
			t.Fatalf("row %d op %d kind %d style %d %d:%d data %q: Go %q, Lean %q",
				i, c.Op, c.Kind, c.Style, c.Left, c.Right, c.Data, got, c.Want)
		}
	}
	t.Logf("%d resource escaping observations agree", len(cases))
}
