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

func observeTreeBackup(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return false
}

func TestGoLeanTreeBackupTokens(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_BACKUP_TOKENS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, peek int, slots [3]item, t2, t1 item) {
		t.Helper()
		var original *Tree
		if present != 0 {
			original = &Tree{Name: "source", ParseName: "parent", Root: &ListNode{}, Mode: ParseComments,
				text: "source text", funcs: []map[string]any{{}}, lex: &lexer{},
				token: slots, peekCount: peek, vars: []string{"$v"},
				treeSet: map[string]*Tree{"reuse": nil}, actionLine: -1, rangeDepth: 2, stackDepth: 3,
				leftDelim: "{{", rightDelim: "}}"}
		}
		clone := func() *Tree {
			if original == nil {
				return nil
			}
			copy := *original
			return &copy
		}
		two := clone()
		three := clone()
		twoPanic := observeTreeBackup(func() { two.backup2(t1) })
		threePanic := observeTreeBackup(func() { three.backup3(t2, t1) })

		fmt.Fprintf(out, "%d %d", present, peek)
		for _, token := range []item{slots[0], slots[1], slots[2], t2, t1} {
			fmt.Fprintf(out, " %d %d %d %d", token.typ, token.pos, token.line, len(token.val))
			for i := range len(token.val) {
				fmt.Fprintf(out, " %d", token.val[i])
			}
		}
		fmt.Fprint(out, "@")
		write := func(tree *Tree, panicked bool) {
			if panicked {
				fmt.Fprint(out, "panic")
				return
			}
			incoming := *original
			final := *tree
			final.peekCount, final.token = incoming.peekCount, incoming.token
			untouched := final.Root == incoming.Root && final.lex == incoming.lex && reflect.DeepEqual(final, incoming)
			fmt.Fprintf(out, "%d|%t", tree.peekCount, untouched)
			for _, token := range tree.token {
				fmt.Fprintf(out, "|%d,%d,%d:", token.typ, token.pos, token.line)
				for i := range len(token.val) {
					if i != 0 {
						fmt.Fprint(out, ",")
					}
					fmt.Fprint(out, token.val[i])
				}
			}
		}
		write(two, twoPanic)
		fmt.Fprint(out, "~")
		write(three, threePanic)
		fmt.Fprintln(out)

		if original != nil && !twoPanic && !threePanic {
			if two.next() != t1 || two.next() != slots[0] {
				t.Fatal("backup2 replay changed the source token order")
			}
			if three.next() != t2 || three.next() != t1 || three.next() != slots[0] {
				t.Fatal("backup3 replay changed the source token order")
			}
		}
	}
	slots := [3]item{{typ: itemText, pos: -1, val: "first", line: 9},
		{typ: itemError, pos: 8, val: "\xff", line: -3}, {typ: itemString, pos: 3, val: "last", line: 4}}
	for present := range 2 {
		for _, peek := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, math.MaxInt} {
			for _, pair := range [][2]item{
				{{typ: itemSpace, pos: math.MinInt, val: "\x00", line: math.MaxInt},
					{typ: itemChar, pos: math.MaxInt, val: "é", line: math.MinInt}},
				{{}, {}}, {slots[1], slots[2]}, {slots[2], slots[1]},
			} {
				emit(present, peek, slots, pair[0], pair[1])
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
			emit(random.IntN(2), int(random.Uint64()), [3]item{randomToken(), randomToken(), randomToken()},
				randomToken(), randomToken())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
