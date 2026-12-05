package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type expressionFilterSample struct {
	kind        int
	name        string
	reply       int
	nested      int
	nestedReply int
}

func observeFilterExprList(view []ast.Expr, callback Filter, exported bool) (ret []ast.Expr, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return filterExprList(view, callback, exported), false
}

func TestGoLeanFilterExprList(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_EXPR_LIST_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(input []expressionFilterSample, length int, callback, exported bool) {
		t.Helper()
		var backing []ast.Expr
		if input != nil {
			backing = make([]ast.Expr, len(input))
		}
		ids := map[ast.Expr]int{}
		replies := map[string]int{}
		nestedCalls := map[string]int{}
		type literalProbe struct {
			key    string
			node   *ast.CompositeLit
			before []ast.Expr
		}
		var literals []literalProbe
		kind, fn, exportFlag := 0, 0, 0
		if input != nil {
			kind = 1
		}
		if callback {
			fn = 1
		}
		if exported {
			exportFlag = 1
		}
		fmt.Fprintf(out, "%d %d %d %d", kind, length, fn, exportFlag)
		for i, cell := range input {
			id := i + 1
			fmt.Fprintf(out, " -1000 %d %d %d %d", cell.kind, cell.reply, cell.nested, cell.nestedReply)
			for j := range len(cell.name) {
				fmt.Fprintf(out, " %d", cell.name[j])
			}
			var value ast.Expr = ast.NewIdent("value")
			switch cell.nested {
			case 1:
				key := string([]byte{255, byte(id)})
				replies[key] = cell.nestedReply
				elts := []ast.Expr{&ast.KeyValueExpr{Key: ast.NewIdent(key), Value: ast.NewIdent("nested")}, ast.NewIdent("keep")}
				lit := &ast.CompositeLit{Elts: elts, Incomplete: id%2 == 0}
				value = lit
				literals = append(literals, literalProbe{key, lit, append([]ast.Expr(nil), elts...)})
			case 2:
				value = (*ast.CompositeLit)(nil)
			}
			var exp ast.Expr
			switch cell.kind {
			case 0:
				exp = ast.NewIdent("ordinary")
			case 1:
				exp = nil
			case 2:
				exp = value
			case 3:
				replies[cell.name] = cell.reply
				exp = &ast.KeyValueExpr{Key: ast.NewIdent(cell.name), Value: value}
			case 4:
				exp = &ast.KeyValueExpr{Key: &ast.BasicLit{Value: "key"}, Value: value}
			case 5:
				exp = (*ast.KeyValueExpr)(nil)
			case 6:
				exp = &ast.KeyValueExpr{Key: (*ast.Ident)(nil), Value: value}
			}
			backing[i] = exp
			if exp != nil {
				identity := id
				if cell.kind == 5 {
					identity = 100
				} else if cell.kind == 2 && cell.nested == 2 {
					identity = 101
				}
				ids[exp] = identity
			}
		}
		calls := []string{}
		var filter Filter
		if callback {
			filter = func(name string) bool {
				calls = append(calls, name)
				nestedCalls[name]++
				answer, ok := replies[name]
				if !ok {
					t.Fatalf("unexpected callback key %q", name)
				}
				if answer == 2 {
					panic("filter callback stopped")
				}
				return answer == 1
			}
		}
		got, panicked := observeFilterExprList(backing[:length], filter, exported)
		size := "panic"
		if !panicked {
			size = strconv.Itoa(len(got))
			if (got == nil) != (backing == nil) || cap(got) != cap(backing) ||
				(cap(got) > 0 && &got[:cap(got)][0] != &backing[0]) {
				t.Fatal("filterExprList changed slice identity or capacity")
			}
		}
		for _, probe := range literals {
			shrunk := nestedCalls[probe.key] != 0 && replies[probe.key] == 0
			if shrunk {
				if len(probe.node.Elts) != 1 || probe.node.Elts[0] != probe.before[1] || !probe.node.Incomplete {
					t.Fatal("nested composite failed to keep its non-keyed element")
				}
			} else if len(probe.node.Elts) != 2 || probe.node.Elts[0] != probe.before[0] ||
				probe.node.Elts[1] != probe.before[1] || probe.node.Incomplete != (probe.key[1]%2 == 0) {
				t.Fatal("unexpected nested composite writes")
			}
		}
		backingWire := "nil"
		if backing != nil {
			parts := make([]string, len(backing))
			for i, exp := range backing {
				parts[i] = strconv.Itoa(ids[exp])
			}
			backingWire = strings.Join(parts, ",")
		}
		callWire := make([]string, len(calls))
		for i, name := range calls {
			raw := make([]string, len(name))
			for j := range len(name) {
				raw[j] = strconv.Itoa(int(name[j]))
			}
			callWire[i] = strconv.Itoa(len(raw)) + ":" + strings.Join(raw, ",")
		}
		fmt.Fprintf(out, "~%s:%s@%s\n", size, backingWire, strings.Join(callWire, "|"))
	}
	emit(nil, 0, false, false)
	emit([]expressionFilterSample{}, 0, true, true)
	emit([]expressionFilterSample{{kind: 0}}, 0, false, true)
	emit([]expressionFilterSample{{kind: 0}, {kind: 1}}, 2, false, false)
	emit([]expressionFilterSample{{kind: 3, name: "drop", nested: 1}, {kind: 0}}, 2, true, false)
	emit([]expressionFilterSample{{kind: 3, name: "\xff\x00\x00", reply: 1, nested: 1}, {kind: 4, nested: 1, nestedReply: 1}}, 2, true, true)
	emit([]expressionFilterSample{{kind: 3, name: "no"}, {kind: 2, nested: 1}, {kind: 2, nested: 1, nestedReply: 2}}, 3, true, false)
	emit([]expressionFilterSample{{kind: 3, name: "no"}, {kind: 2, nested: 2}}, 2, true, false)
	emit([]expressionFilterSample{{kind: 3, name: "", reply: 2, nested: 1}}, 1, true, true)
	emit([]expressionFilterSample{{kind: 3, name: "nil callback"}}, 1, false, false)
	emit([]expressionFilterSample{{kind: 5}, {kind: 2, nested: 1}}, 2, true, false)
	emit([]expressionFilterSample{{kind: 6, nested: 1}}, 1, true, true)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			cells := make([]expressionFilterSample, rng.IntN(10))
			for i := range cells {
				kind := rng.IntN(7)
				nested := 0
				if kind == 2 || kind == 3 || kind == 4 || kind == 6 {
					nested = rng.IntN(3)
					if kind == 2 && nested == 0 {
						nested = 1
					}
				}
				raw := make([]byte, rng.IntN(8))
				for j := range raw {
					raw[j] = byte(rng.Uint32())
				}
				key := "k" + string(raw) + string([]byte{byte(i)})
				cells[i] = expressionFilterSample{kind, key, rng.IntN(3), nested, rng.IntN(3)}
			}
			emit(cells, rng.IntN(len(cells)+1), rng.IntN(7) != 0, rng.IntN(2) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
