package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

func observeTreeLifecycle(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return false
}

func lifecycleBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func lifecycleFuncMap(code int) map[string]any {
	if code == 0 {
		return nil
	}
	var typedNilFunc func()
	values := []any{nil, nil, typedNilFunc, func() string { return "ordinary" }}
	code--
	result := make(map[string]any)
	if n := code / 4; n != 0 {
		result["break"] = values[n]
	}
	if n := code % 4; n != 0 {
		result["continue"] = values[n]
	}
	return result
}

func TestGoLeanTreeLifecycle(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_LIFECYCLE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present int, mode Mode, lexerMode, treeSetMode, stack int, input []int, capacity int) {
		t.Helper()
		var funcs []map[string]any
		if input != nil {
			funcs = make([]map[string]any, len(input), capacity)
			for i, code := range input {
				funcs[i] = lifecycleFuncMap(code)
			}
		}

		old := lex("old", "left", "", "")
		old.options = lexOptions{emitComment: true, breakOK: true, continueOK: true}
		oldSet := map[string]*Tree{"old": nil}
		newSet := map[string]*Tree{"new": nil}
		sets := []map[string]*Tree{nil, oldSet, newSet}
		setID := map[uintptr]int{0: 0, reflect.ValueOf(oldSet).Pointer(): 1, reflect.ValueOf(newSet).Pointer(): 2}
		newLexer := lex("new", "right", "", "")
		lexers := []*lexer{nil, old, newLexer}
		lexerID := map[*lexer]int{nil: 0, old: 1, newLexer: 2}

		base := Tree{Name: "source", ParseName: "parent", Root: &ListNode{}, Mode: mode,
			text: "source text", funcs: []map[string]any{nil}, lex: old,
			token: [3]item{{typ: itemText, pos: -1, line: 7, val: "token"},
				{typ: itemError, pos: 8, line: -3}, {typ: itemString, pos: 3, line: 4}},
			peekCount: 3, vars: []string{"old"}, treeSet: oldSet, actionLine: -1, rangeDepth: 2,
			stackDepth: stack, leftDelim: "{{", rightDelim: "}}"}
		started, stopped := &Tree{}, &Tree{}
		*started, *stopped = base, base
		if present == 0 {
			started, stopped = nil, nil
		}
		var lexerBefore lexer
		if lexers[lexerMode] != nil {
			lexerBefore = *lexers[lexerMode]
		}
		startPanic := observeTreeLifecycle(func() { started.startParse(funcs, lexers[lexerMode], sets[treeSetMode]) })
		oldAfterStart := *old
		stopPanic := observeTreeLifecycle(stopped.stopParse)
		if !reflect.DeepEqual(*old, oldAfterStart) {
			t.Fatal("stopParse changed the detached lexer")
		}
		if supplied := lexers[lexerMode]; supplied != nil {
			read := *supplied
			if present != 0 {
				read.options = lexerBefore.options
			}
			if !reflect.DeepEqual(read, lexerBefore) {
				t.Fatal("startParse changed lexer fields outside options")
			}
		}
		if started != nil {
			if started.lex != lexers[lexerMode] ||
				reflect.ValueOf(started.treeSet).Pointer() != reflect.ValueOf(sets[treeSetMode]).Pointer() ||
				(started.funcs == nil) != (funcs == nil) || len(started.funcs) != len(funcs) ||
				cap(started.funcs) != cap(funcs) {
				t.Fatal("startParse changed an input identity")
			}
			if cap(funcs) > 0 && &started.funcs[:1][0] != &funcs[:1][0] {
				t.Fatal("startParse copied the function slice backing")
			}
			for i, entry := range started.funcs {
				if reflect.ValueOf(entry).Pointer() != reflect.ValueOf(funcs[i]).Pointer() {
					t.Fatal("startParse copied a function map")
				}
			}
		}

		fmt.Fprintf(out, "%d %d %d %d %d %d %d", present, mode, lexerMode, treeSetMode, stack, lifecycleBit(input != nil), capacity)
		for _, code := range input {
			fmt.Fprintf(out, " %d", code)
		}
		fmt.Fprint(out, "@")
		write := func(tree *Tree, panicked, starting bool) {
			t.Helper()
			if panicked {
				fmt.Fprint(out, "panic|")
			} else {
				fmt.Fprint(out, "ok|")
			}
			if tree == nil {
				fmt.Fprint(out, "nil")
				return
			}
			read := *tree
			read.lex, read.vars, read.funcs, read.treeSet = base.lex, base.vars, base.funcs, base.treeSet
			if starting {
				read.Root, read.stackDepth = base.Root, base.stackDepth
			}
			unchanged := read.Root == base.Root && reflect.DeepEqual(read, base)
			fmt.Fprintf(out, "%t,%d,", tree.Root != nil, tree.Mode)
			if tree.lex == nil {
				fmt.Fprint(out, "nil,")
			} else {
				id, ok := lexerID[tree.lex]
				if !ok {
					t.Fatal("unexpected lexer identity")
				}
				fmt.Fprintf(out, "%d,%t,%t,%t,", id, tree.lex.options.emitComment,
					tree.lex.options.breakOK, tree.lex.options.continueOK)
			}
			if tree.vars == nil {
				fmt.Fprint(out, "nil")
			} else {
				var vars []string
				for _, value := range tree.vars {
					var encoded []string
					for i := range len(value) {
						encoded = append(encoded, fmt.Sprint(value[i]))
					}
					vars = append(vars, strings.Join(encoded, ","))
				}
				fmt.Fprint(out, strings.Join(vars, ";"))
			}
			set, ok := setID[reflect.ValueOf(tree.treeSet).Pointer()]
			if !ok {
				t.Fatal("unexpected tree set identity")
			}
			fmt.Fprintf(out, ",%t,%d,%d,%d,%t", tree.funcs != nil, cap(tree.funcs), set, tree.stackDepth, unchanged)
		}
		write(started, startPanic, true)
		fmt.Fprint(out, "~")
		write(stopped, stopPanic, false)
		fmt.Fprintln(out)
	}

	for present := range 2 {
		for _, mode := range []Mode{0, ParseComments, SkipFuncCheck, ParseComments | SkipFuncCheck} {
			for lexer := range 3 {
				for _, example := range []struct {
					stack, set int
					maps       []int
					capacity   int
				}{
					{math.MaxInt, 0, nil, 0}, {math.MinInt, 1, []int{}, 3},
					{7, 2, []int{0, 6, 11}, 5}, {0, 2, []int{1, 13, 4}, 3},
				} {
					emit(present, mode, lexer, example.set, example.stack, example.maps, example.capacity)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			var maps []int
			capacity := 0
			if random.IntN(3) != 0 {
				maps = make([]int, random.IntN(8))
				capacity = len(maps) + random.IntN(6)
				for i := range maps {
					maps[i] = random.IntN(17)
				}
			}
			emit(random.IntN(2), Mode(random.Uint64()), random.IntN(3), random.IntN(3), int(random.Uint64()), maps, capacity)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
