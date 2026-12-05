package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

func observeTreeLookahead(call func() item) (token item, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func TestGoLeanTreeLookahead(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_LOOKAHEAD"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, peek, hasLexer, warm int, slots [3]item, content string) {
		t.Helper()
		var original *Tree
		var initialLexer, afterLexer *lexer
		var fetched item
		afterCode := 0
		if hasLexer != 0 {
			initialLexer = lex("fixture", content, "", "")
			initialLexer.options.emitComment = true
			for range warm {
				initialLexer.nextItem()
			}
			copy := *initialLexer
			fetched = copy.nextItem()
			afterLexer = &copy
			afterCode = 2
			if reflect.DeepEqual(initialLexer, afterLexer) {
				afterCode = 1
			}
		}
		if present != 0 {
			original = &Tree{Name: "source", ParseName: "parent", Root: &ListNode{}, Mode: ParseComments,
				text: "source text", funcs: []map[string]any{{}}, lex: initialLexer,
				token: slots, peekCount: peek, vars: []string{"$v"},
				treeSet: map[string]*Tree{"reuse": nil}, actionLine: -1, rangeDepth: 2, stackDepth: 3,
				leftDelim: "{{", rightDelim: "}}"}
		}
		clone := func() (*Tree, *lexer) {
			if original == nil {
				return nil, nil
			}
			copy := *original
			if original.lex != nil {
				l := *original.lex
				copy.lex = &l
			}
			return &copy, copy.lex
		}
		next, nextLexer := clone()
		look, lookLexer := clone()
		nextToken, nextPanic := observeTreeLookahead(next.next)
		peekToken, peekPanic := observeTreeLookahead(look.peek)

		fmt.Fprintf(out, "%d %d %d %d", present, peek, hasLexer, afterCode)
		for _, token := range []item{slots[0], slots[1], slots[2], fetched} {
			fmt.Fprintf(out, " %d %d %d %d", token.typ, token.pos, token.line, len(token.val))
			for i := range len(token.val) {
				fmt.Fprintf(out, " %d", token.val[i])
			}
		}
		fmt.Fprint(out, "@")
		writeToken := func(token item) {
			fmt.Fprintf(out, "%d,%d,%d:", token.typ, token.pos, token.line)
			for i := range len(token.val) {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				fmt.Fprint(out, token.val[i])
			}
		}
		write := func(tree *Tree, originalPointer *lexer, returned item, panicked bool) {
			t.Helper()
			if panicked {
				fmt.Fprint(out, "panic")
			} else {
				writeToken(returned)
			}
			if tree == nil {
				fmt.Fprint(out, "|nil")
				return
			}
			stateCode := 0
			if tree.lex != originalPointer {
				t.Fatal("lookahead changed the lexer pointer")
			}
			if tree.lex != nil {
				switch {
				case reflect.DeepEqual(tree.lex, initialLexer):
					stateCode = 1
				case reflect.DeepEqual(tree.lex, afterLexer):
					stateCode = afterCode
				default:
					t.Fatalf("unexpected lexer state with text %q and count %d", content, peek)
				}
			}
			incoming := *original
			final := *tree
			final.peekCount, final.token, final.lex = incoming.peekCount, incoming.token, incoming.lex
			untouched := final.Root == incoming.Root && reflect.DeepEqual(final, incoming)
			fmt.Fprintf(out, "|%d|%d|%t", tree.peekCount, stateCode, untouched)
			for _, token := range tree.token {
				fmt.Fprint(out, "|")
				writeToken(token)
			}
		}
		write(next, nextLexer, nextToken, nextPanic)
		fmt.Fprint(out, "~")
		write(look, lookLexer, peekToken, peekPanic)
		fmt.Fprintln(out)
	}

	slots := [3]item{{typ: itemText, pos: -1, val: "first", line: 9},
		{typ: itemError, pos: 8, val: "\xff", line: -3}, {typ: itemString, pos: 3, val: "last", line: 4}}
	vocabulary := []string{"", "literal text\n", "{{ .Field }}", "prefix {{/* comment */}} suffix", "{{if .}}text{{end}}"}
	for present := range 2 {
		for _, peek := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, math.MaxInt} {
			for hasLexer := range 2 {
				for i, content := range vocabulary {
					emit(present, peek, hasLexer, i%3, slots, content)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		randomToken := func() item {
			raw := make([]byte, random.IntN(21))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			return item{typ: itemType(int(random.Uint64())), pos: Pos(random.Uint64()),
				line: int(random.Uint64()), val: string(raw)}
		}
		for range 17_000 {
			emit(random.IntN(2), random.IntN(8)-2, random.IntN(2), random.IntN(5),
				[3]item{randomToken(), randomToken(), randomToken()}, vocabulary[random.IntN(len(vocabulary))])
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
