package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type regexpParseFixture struct {
	Flags, Prior      int
	Text, Class, Want string
}

func parseResult(re *Regexp, err error) string {
	if err != nil {
		e := err.(*Error)
		return string(e.Code) + ":" + compositeBytes(e.Expr)
	}
	return compositeTree(re)
}

func classResult(rest string, err error) string {
	if err != nil {
		e := err.(*Error)
		return string(e.Code) + ":" + compositeBytes(e.Expr)
	}
	return compositeBytes(rest)
}

func checkRegexpParse(t *testing.T, c regexpParseFixture) []string {
	t.Helper()
	flags := Flags(c.Flags)
	re, err := parse(c.Text, flags)
	if flags&Literal != 0 && err == nil && (re.Op != OpLiteral || string(re.Rune) != c.Text) {
		t.Fatal("literal mode changed the source text")
	}
	internal := parseResult(re, err)
	public := parseResult(Parse(c.Text, flags))
	p := parser{flags: flags, tmpClass: []rune{90, 92}}
	if c.Prior != 0 {
		p.literal('A')
		p.literal('b')
	}
	rest, err := p.parseClass("[" + c.Class)
	stack := make([]string, 0, len(p.stack))
	for _, re := range p.stack {
		stack = append(stack, compositeTree(re))
	}
	scratch := make([]string, 0, len(p.tmpClass))
	for _, r := range p.tmpClass {
		scratch = append(scratch, strconv.FormatInt(int64(r), 10))
	}
	class := fmt.Sprintf("%s;%d,%d,%d;%s;%s", classResult(rest, err), p.numRegexp, p.numRunes, p.repeats,
		strings.Join(stack, ":"), strings.Join(scratch, ","))
	return []string{internal, public, class}
}

func TestGoLeanRegexpParse(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c regexpParseFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parse observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		got, want := checkRegexpParse(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, value, want[part])
			}
		}
	}
}
