package parse

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func reviewLexerPanic(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return
}

func TestGoLeanLexerNextIgnoreReview(t *testing.T) {
	type nextCase struct {
		input          string
		pos            Pos
		line           int
		eof            bool
		want           rune
		wantPos        Pos
		wantLine       int
		wantEOF, panic bool
	}
	cases := []nextCase{
		{"xé🙂\n", 1, 15, true, 'é', 3, 15, true, false},
		{"xé🙂\n", 3, 15, false, '🙂', 7, 15, false, false},
		{"xé🙂\n", 7, math.MaxInt, true, '\n', 8, math.MinInt, true, false},
		{"\r\n", 0, 15, false, '\r', 1, 15, false, false},
		{"x", 1, 15, false, eof, 1, 15, true, false},
		{"x", -1, 15, true, 0, -1, 15, true, true},
	}
	observeNext := func(call func(*lexer) rune) int {
		failures := 0
		for _, c := range cases {
			l := lex("ordinary", c.input, "{{", "}}")
			l.pos, l.line, l.atEOF = c.pos, c.line, c.eof
			l.start, l.startLine = 2, -10
			want := *l
			want.pos, want.line, want.atEOF = c.wantPos, c.wantLine, c.wantEOF
			var got rune
			failed := reviewLexerPanic(func() { got = call(l) })
			if failed != c.panic || !failed && got != c.want || !reflect.DeepEqual(*l, want) {
				failures++
			}
		}
		return failures
	}
	byteStride := func(l *lexer) rune {
		before := l.pos
		got := l.next()
		if got != eof {
			l.pos = before + 1
		}
		return got
	}
	clearEOF := func(l *lexer) rune {
		got := l.next()
		if got != eof {
			l.atEOF = false
		}
		return got
	}
	if real, byteFailures, stickyFailures := observeNext((*lexer).next), observeNext(byteStride), observeNext(clearEOF); real != 0 || byteFailures != 2 || stickyFailures != 2 {
		t.Fatalf("next mismatch counts real=%d byte stride=%d clear EOF=%d", real, byteFailures, stickyFailures)
	}
	type ignoreCase struct {
		input                   string
		start, pos              Pos
		line, startLine         int
		wantLine, wantStartLine int
		panic                   bool
	}
	ignores := []ignoreCase{
		{"\n\nx\n\r\ny", 2, 6, 10, 6, 12, 12, false},
		{"\nxy\n", 1, 3, 10, 4, 10, 10, false},
		{"a\nb", 1, 2, math.MaxInt, 31, math.MinInt, math.MinInt, false},
		{"abc", 2, 2, 19, -2, 19, 19, false},
		{"abc", 2, 1, 19, -2, 19, -2, true},
	}
	observeIgnore := func(call func(*lexer)) int {
		failures := 0
		for _, c := range ignores {
			l := lex("ordinary", c.input, "{{", "}}")
			l.start, l.pos, l.line, l.startLine = c.start, c.pos, c.line, c.startLine
			l.atEOF = true
			want := *l
			want.line, want.startLine = c.wantLine, c.wantStartLine
			if !c.panic {
				want.start = c.pos
			}
			failed := reviewLexerPanic(func() { call(l) })
			if failed != c.panic || !reflect.DeepEqual(*l, want) {
				failures++
			}
		}
		return failures
	}
	countPrefix := func(l *lexer) {
		start := l.start
		l.ignore()
		l.line += strings.Count(l.input[:start], "\n")
		l.startLine = l.line
	}
	staleStartLine := func(l *lexer) {
		startLine := l.startLine
		l.ignore()
		l.startLine = startLine
	}
	if real, prefixFailures, staleFailures := observeIgnore((*lexer).ignore), observeIgnore(countPrefix), observeIgnore(staleStartLine); real != 0 || prefixFailures != 2 || staleFailures != 4 {
		t.Fatalf("ignore mismatch counts real=%d count prefix=%d stale start line=%d", real, prefixFailures, staleFailures)
	}
	var absent *lexer
	if !reviewLexerPanic(func() { absent.next() }) || !reviewLexerPanic(absent.ignore) {
		t.Fatal("nil lexer did not panic")
	}
	t.Log("next: 0 real, 2 byte-stride, 2 dropped sticky EOF; ignore: 0 real, 2 full-prefix count, 4 stale startLine")
}
