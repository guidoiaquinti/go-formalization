package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unsafe"
)

type parserEscapeFixture struct {
	Flags, Count       int
	Whole, Input, Want string
}

func escapeBytes(s string) string {
	text := make([]string, 0, len(s))
	for i := range len(s) {
		text = append(text, strconv.Itoa(int(s[i])))
	}
	return strings.Join(text, ",")
}

func escapeRanges(s []rune) string {
	text := make([]string, 0, len(s))
	for _, rune := range s {
		text = append(text, strconv.Itoa(int(rune)))
	}
	return strings.Join(text, ",")
}

func escapeIssue(err error) string {
	e := err.(*Error)
	return fmt.Sprintf("error:%s:%s", e.Code, escapeBytes(e.Expr))
}

func showEscape(r rune, rest string, err error) string {
	if err != nil {
		return escapeIssue(err)
	}
	return fmt.Sprintf("%d:%s", r, escapeBytes(rest))
}

func showGroup(out, backing, scratch []rune) string {
	shared := 0
	if unsafe.SliceData(out) == unsafe.SliceData(backing) {
		shared = 1
	}
	return fmt.Sprintf("%s/%s/%s/%d", escapeRanges(out), escapeRanges(backing), escapeRanges(scratch), shared)
}

func showClassMatch(out, backing, scratch []rune, rest string, err error) string {
	if err != nil {
		return escapeIssue(err)
	}
	if out == nil {
		return "-"
	}
	return showGroup(out, backing, scratch) + ":" + escapeBytes(rest)
}

func checkParserEscapes(t *testing.T, c parserEscapeFixture) string {
	t.Helper()
	var flags Flags
	if c.Flags&1 != 0 {
		flags |= FoldCase
	}
	if c.Flags&2 != 0 {
		flags |= PerlX
	}
	newParser := func() parser { return parser{flags: flags, tmpClass: []rune{200, 201, 0, 9}} }
	p := newParser()
	escaped := showEscape(p.parseEscape("\\" + c.Input))
	classChar := showEscape(p.parseClassChar(c.Input, c.Whole))

	p = newParser()
	perlStorage := []rune{243, 253, 270, 275, 500, 503}
	perl, tail := p.parsePerlClassEscape(c.Input, perlStorage[:c.Count*2])
	perlResult := showClassMatch(perl, perlStorage, p.tmpClass, tail, nil)

	p = newParser()
	namedStorage := []rune{243, 253, 270, 275, 500, 503}
	named, tail, err := p.parseNamedClass(c.Input, namedStorage[:c.Count*2])
	namedResult := showClassMatch(named, namedStorage, p.tmpClass, tail, err)

	p = newParser()
	groupStorage := []rune{243, 253, 270, 275, 500, 503}
	sign := 1
	if c.Flags&4 != 0 {
		sign = -1
	}
	merged := p.appendGroup(groupStorage[:c.Count*2], charGroup{sign: sign, class: []rune{'A', 'C', 'a', 'c'}})
	for _, rune := range []rune{0, 'A', 'B', 'C', 'D', 'a', 'b', 'c', 'd', 'K', 243, 253, 268, 270, 275, unicode.MaxRune} {
		target := ('A' <= rune && rune <= 'C') || ('a' <= rune && rune <= 'c')
		old := c.Count >= 1 && rune >= 243 && rune <= 253 || c.Count >= 2 && rune >= 270 && rune <= 275
		want := old || (target == (sign > 0))
		found := false
		for i := 0; i < len(merged); i += 2 {
			if merged[i] <= rune && rune <= merged[i+1] {
				found = true
			}
		}
		if found != want {
			t.Fatalf("group membership U+%04X got %t, want %t", rune, found, want)
		}
	}
	return strings.Join([]string{escaped, classChar, perlResult, namedResult, showGroup(merged, groupStorage, p.tmpClass)}, "|")
}

func TestGoLeanParserEscapes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSER_ESCAPES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c parserEscapeFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parser escape observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := checkParserEscapes(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
