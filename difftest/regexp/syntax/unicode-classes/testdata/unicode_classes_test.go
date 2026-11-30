package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

type unicodeClassFixture struct {
	Registry          bool
	Name, Input, Want string
	Flags             int
}

func testUnicodeSet(table *unicode.RangeTable) string {
	if table == nil {
		return "-"
	}
	var rows []string
	for _, r := range table.R16 {
		rows = append(rows, fmt.Sprintf("%d,%d,%d", r.Lo, r.Hi, r.Stride))
	}
	for _, r := range table.R32 {
		rows = append(rows, fmt.Sprintf("%d,%d,%d", r.Lo, r.Hi, r.Stride))
	}
	if len(rows) == 0 {
		return "_"
	}
	return strings.Join(rows, ",")
}

func testUnicodeRunes(runes []rune) string {
	out := make([]string, 0, len(runes))
	for _, r := range runes {
		out = append(out, strconv.Itoa(int(r)))
	}
	return strings.Join(out, ",")
}

func testUnicodeBytes(s string) string {
	out := make([]string, 0, len(s))
	for i := range len(s) {
		out = append(out, strconv.Itoa(int(s[i])))
	}
	return strings.Join(out, ",")
}

func testUnicodeAliases(data map[string]string) string {
	var items []string
	for key, value := range maps.All(data) {
		items = append(items, key+"="+value)
	}
	slices.Sort(items)
	return strings.Join(items, ",")
}

func testUnicodeClass(c unicodeClassFixture) string {
	if c.Registry {
		initAliases()
		return testUnicodeAliases(aliases.categories) + "|" + testUnicodeAliases(aliases.scripts)
	}
	tab, fold, sign := unicodeTable(c.Name)
	selection := fmt.Sprintf("%d;%s;%s", sign, testUnicodeSet(tab), testUnicodeSet(fold))
	p := parser{tmpClass: []rune{90, 92}}
	if c.Flags&1 != 0 {
		p.flags |= FoldCase
	}
	if c.Flags&2 != 0 {
		p.flags |= UnicodeGroups
	}
	out, rest, err := p.parseUnicodeClass(c.Input, []rune{1, 3, 257, 259})
	if err != nil {
		issue := err.(*Error)
		return fmt.Sprintf("%s|error:%s:%s", selection, issue.Code, testUnicodeBytes(issue.Expr))
	}
	if out == nil {
		return selection + "|-"
	}
	return fmt.Sprintf("%s|%s;%s;%s", selection, testUnicodeRunes(out), testUnicodeRunes(p.tmpClass), testUnicodeBytes(rest))
}

func TestGoLeanUnicodeClasses(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_UNICODE_CLASSES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c unicodeClassFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d Unicode class rows including the complete alias snapshot", i)
				return
			}
			t.Fatal(err)
		}
		if got := testUnicodeClass(c); got != c.Want {
			t.Fatalf("case %d name %q input %q flags %d: Go got %q, Lean predicted %q", i, c.Name, c.Input, c.Flags, got, c.Want)
		}
	}
}
