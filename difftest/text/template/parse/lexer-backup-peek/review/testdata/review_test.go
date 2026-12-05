package parse

import (
	"testing"
	"unicode/utf8"
)

func TestGoLeanLexerBackupPeekReview(t *testing.T) {
	checkBackup := func(call func(*lexer)) bool {
		l := &lexer{input: "é\n", pos: 3, line: 8}
		call(l)
		if l.pos != 2 || l.line != 7 {
			return false
		}
		call(l)
		return l.pos == 0 && l.line == 7
	}
	if !checkBackup((*lexer).backup) || checkBackup(func(l *lexer) {
		l.pos--
		if l.input[l.pos] == '\n' {
			l.line--
		}
	}) {
		t.Fatal("backup control failed to distinguish stepping back by a single byte")
	}

	checkPeek := func(call func(*lexer) rune) bool {
		interior := &lexer{input: "é", pos: 1, line: 7}
		end := &lexer{input: "é", pos: 2, line: 7}
		return call(interior) == utf8.RuneError && interior.pos == 0 && interior.line == 7 &&
			call(end) == eof && end.pos == 2 && end.atEOF && end.line == 7
	}
	if !checkPeek((*lexer).peek) || checkPeek(func(l *lexer) rune {
		snapshot := *l
		return snapshot.next()
	}) {
		t.Fatal("peek control failed to distinguish reading a copy of the lexer")
	}
}
