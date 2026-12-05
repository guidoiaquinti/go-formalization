package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func observeLexerBackupPeek[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func TestGoLeanLexerBackupPeek(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_LEXER_BACKUP_PEEK"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, pos, line, eofFlag int, input string) {
		t.Helper()
		var original *lexer
		if present != 0 {
			original = lex("fixture", input, "<%", "%>")
			original.pos = Pos(pos)
			original.line = line
			original.atEOF = eofFlag != 0
			original.start, original.startLine = -2, 3
			original.item = item{typ: itemText, pos: -1, line: 9, val: "before"}
			original.insideAction = true
			original.parenDepth = 4
			original.options.emitComment = true
		}
		clone := func() *lexer {
			if original == nil {
				return nil
			}
			copy := *original
			return &copy
		}
		backed, peeked := clone(), clone()
		_, backupPanic := observeLexerBackupPeek(func() struct{} {
			backed.backup()
			return struct{}{}
		})
		rune, peekPanic := observeLexerBackupPeek(peeked.peek)

		fmt.Fprintf(out, "%d %d %d %d %d", present, pos, line, eofFlag, strconv.IntSize)
		for i := range len(input) {
			fmt.Fprintf(out, " %d", input[i])
		}
		fmt.Fprint(out, "@")
		state := func(got *lexer) {
			if got == nil {
				fmt.Fprint(out, "|nil")
				return
			}
			read := *got
			read.pos, read.line, read.atEOF = original.pos, original.line, original.atEOF
			fmt.Fprintf(out, "|%d,%d,%t,%t", got.pos, got.line, got.atEOF, reflect.DeepEqual(read, *original))
		}
		if backupPanic {
			fmt.Fprint(out, "panic")
		} else {
			fmt.Fprint(out, "ok")
		}
		state(backed)
		if peekPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprintf(out, "~%d", rune)
		}
		state(peeked)
		fmt.Fprintln(out)
	}

	for present := range 2 {
		for eof := range 2 {
			for _, input := range []string{"", "\n", "a\nb", "é", "🙂\n", "\xff\n", "\xe2\x82"} {
				for i, pos := range []int{-1, 0, 1, len(input) - 1, len(input), len(input) + 1} {
					lines := []int{1, 0, math.MaxInt, math.MinInt, 19, -19}
					emit(present, pos, lines[i], eof, input)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, random.IntN(21))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			input := string(raw)
			if random.IntN(2) == 0 {
				input += "é\n🙂"
			}
			emit(random.IntN(2), random.IntN(len(input)+5)-2, int(random.Uint64()), random.IntN(2), input)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
