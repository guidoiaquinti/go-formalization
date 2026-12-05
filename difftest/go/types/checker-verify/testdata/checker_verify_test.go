package types

import (
	"bufio"
	"fmt"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerVerify(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_VERIFY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	type item struct {
		bound, arg Type
		cause      string
	}
	add := func(checker *Checker, params []*TypeParam, args []Type, causes []string, context bool, expectedVisits int) {
		t.Helper()
		original := make([]Type, len(params))
		originalPending := make([]bool, len(params))
		for i, param := range params {
			original[i] = param.bound
			if iface, ok := param.bound.(*Interface); ok {
				originalPending[i] = iface.tset == nil
			}
		}
		var ctx *Context
		ctxFlag := 0
		if context {
			ctx = NewContext()
			ctxFlag = 1
		}
		var index int
		var result error
		var raised any
		func() {
			defer func() { raised = recover() }()
			index, result = checker.verify(5, params, args, ctx)
		}()
		decision := "-1"
		switch {
		case len(params) != len(args):
			msg, ok := raised.(string)
			if !ok || !strings.HasSuffix(msg, "/go/types/subst.go:21: assertion failed") {
				t.Fatalf("arity panic = %T %v", raised, raised)
			}
			decision = "panic:arity"
		case !context && len(params) > 0:
			msg, ok := raised.(string)
			if !ok || !strings.HasSuffix(msg, "/go/types/subst.go:59: assertion failed") {
				t.Fatalf("context panic = %T %v", raised, raised)
			}
			decision = "panic:context"
		default:
			if raised != nil {
				t.Fatalf("unexpected panic %v", raised)
			}
			wantIndex := -1
			for i, cause := range causes {
				if cause != "" {
					wantIndex = i
					break
				}
			}
			if index != wantIndex {
				t.Fatalf("index %d, want %d", index, wantIndex)
			}
			if wantIndex < 0 {
				if result != nil {
					t.Fatalf("successful verify returned %v", result)
				}
			} else {
				if result == nil || result.Error() != causes[wantIndex] {
					t.Fatalf("verify result %v, want %q", result, causes[wantIndex])
				}
				decision = fmt.Sprintf("%d:%s", index, result)
			}
		}
		for i, param := range params {
			if _, wasInterface := original[i].(*Interface); wasInterface {
				if param.bound != original[i] {
					t.Fatalf("explicit bound %d replaced", i)
				}
				if originalPending[i] && (original[i].(*Interface).tset != nil) != (i < expectedVisits) {
					t.Fatalf("type set initialization at parameter %d, expected visited count %d", i, expectedVisits)
				}
			} else {
				now, changed := param.bound.(*Interface)
				if changed != (i < expectedVisits) || changed && (!now.implicit || now.NumEmbeddeds() != 1 || now.EmbeddedType(0) != original[i]) {
					t.Fatalf("implicit bound normalization at parameter %d, expected visited count %d", i, expectedVisits)
				}
			}
		}
		fmt.Fprintf(rows, "%d %d %d", ctxFlag, len(args), len(params))
		for _, cause := range causes {
			if cause == "" {
				fmt.Fprint(rows, " -1")
				continue
			}
			points := []rune(cause)
			fmt.Fprintf(rows, " %d", len(points))
			for _, point := range points {
				fmt.Fprintf(rows, " %d", point)
			}
		}
		fmt.Fprintf(rows, "|%d:%s\n", expectedVisits, decision)
	}
	plain := func(items []item, context bool, arity int) {
		pkg := NewPackage("probe/verify", "probe")
		checker := NewChecker(&Config{}, token.NewFileSet(), pkg, nil)
		params := make([]*TypeParam, len(items))
		args := make([]Type, arity)
		causes := make([]string, len(items))
		visits := 0
		for i, w := range items {
			params[i] = checker.newTypeParam(NewTypeName(token.Pos(i+1), pkg, fmt.Sprintf("T%d", i), nil), w.bound)
			if i < len(args) {
				args[i] = w.arg
			}
			causes[i] = w.cause
		}
		for i := len(items); i < len(args); i++ {
			args[i] = Typ[Int]
		}
		if arity == len(items) {
			for _, w := range items {
				visits++
				if !context || w.cause != "" {
					break
				}
			}
		}
		add(checker, params, args, causes, context, visits)
	}
	i, s := Typ[Int], Typ[String]
	const wrongInt = "string does not satisfy int (string missing in int)"
	const wrongString = "int does not satisfy string (int missing in string)"
	for length := range 5 {
		for mask := range 1 << length {
			items := make([]item, length)
			for j := range items {
				if mask&(1<<j) == 0 {
					items[j] = item{i, i, ""}
				} else if j%2 == 0 {
					items[j] = item{i, s, wrongInt}
				} else {
					items[j] = item{s, i, wrongString}
				}
			}
			plain(items, true, length)
		}
	}
	plain(nil, false, 0)
	plain(nil, false, 1)
	plain([]item{{i, s, wrongInt}}, false, 1)
	plain([]item{{i, s, wrongInt}, {s, s, ""}}, false, 1)
	plain([]item{{i, i, ""}}, true, 2)
	for _, arg := range []Type{NewSlice(i), NewSlice(s)} {
		pkg := NewPackage("probe/verify", "probe")
		checker := NewChecker(&Config{}, token.NewFileSet(), pkg, nil)
		p := checker.newTypeParam(NewTypeName(1, pkg, "P", nil), i)
		constraint := NewInterfaceType(nil, []Type{NewUnion([]*Term{NewTerm(true, NewSlice(p))})})
		q := checker.newTypeParam(NewTypeName(2, pkg, "Q", nil), constraint)
		cause := ""
		if arg.(*Slice).Elem() == s {
			cause = "[]string does not satisfy interface{~[]int} ([]string missing in ~[]int)"
		}
		add(checker, []*TypeParam{p, q}, []Type{i, arg}, []string{"", cause}, true, 2)
	}
	add(nil, nil, nil, nil, false, 0)
	for _, witness := range []struct {
		arg   Type
		cause string
	}{{i, ""}, {s, wrongInt}} {
		pkg := NewPackage("probe/verify", "probe")
		checker := NewChecker(&Config{}, token.NewFileSet(), pkg, nil)
		parameter := checker.newTypeParam(NewTypeName(1, pkg, "P", nil), i)
		add(nil, []*TypeParam{parameter}, []Type{witness.arg}, []string{witness.cause}, true, 1)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
