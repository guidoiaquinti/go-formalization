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

func observeTreeNonSpace(call func() item) (token item, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func TestGoLeanTreeNonSpace(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_NONSPACE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, peek, hasLexer, warm int, slots [3]item, content string) {
		t.Helper()
		var original *Tree
		var initialLexer *lexer
		var states []lexer
		var fetched []item
		var destinations []int
		if hasLexer != 0 {
			initialLexer = lex("fixture", content, "", "")
			initialLexer.options.emitComment = true
			for range warm {
				initialLexer.nextItem()
			}
			cursor := *initialLexer
			states = append(states, cursor)
			for {
				token := cursor.nextItem()
				fetched = append(fetched, token)
				match := len(states) + 1
				for i, old := range states {
					if reflect.DeepEqual(cursor, old) {
						match = i + 1
						break
					}
				}
				destinations = append(destinations, match)
				if token.typ != itemSpace {
					if match > len(states) {
						states = append(states, cursor)
					}
					break
				}
				if match <= len(states) {
					t.Fatalf("space token failed to advance fixture lexer")
				}
				states = append(states, cursor)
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
		nextToken, nextPanic := observeTreeNonSpace(next.nextNonSpace)
		peekToken, peekPanic := observeTreeNonSpace(look.peekNonSpace)

		if itemSpace != 18 {
			t.Fatal("model expects pinned itemSpace tag 18")
		}
		fmt.Fprintf(out, "%d %d %d %d", present, peek, hasLexer, len(fetched))
		writeInputToken := func(token item) {
			fmt.Fprintf(out, " %d %d %d %d", token.typ, token.pos, token.line, len(token.val))
			for i := range len(token.val) {
				fmt.Fprintf(out, " %d", token.val[i])
			}
		}
		for _, token := range slots {
			writeInputToken(token)
		}
		for i, token := range fetched {
			fmt.Fprintf(out, " %d", destinations[i])
			writeInputToken(token)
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
				for i, candidate := range states {
					if reflect.DeepEqual(*tree.lex, candidate) {
						stateCode = i + 1
						break
					}
				}
				if stateCode == 0 {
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
		{typ: itemSpace, pos: 8, val: "\xff", line: -3}, {typ: itemSpace, pos: 3, val: "last", line: 4}}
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
			kind := itemType(int(random.Uint64()))
			if random.IntN(2) == 0 {
				kind = itemSpace
			}
			return item{typ: kind, pos: Pos(random.Uint64()),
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
