package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type leanValueSpec struct {
	kind      int
	hasValues bool
	names     []int
}

func (s leanValueSpec) make() ast.Spec {
	switch s.kind {
	case -2:
		return (*ast.ValueSpec)(nil)
	case -1:
		return &ast.TypeSpec{}
	}
	x := &ast.ValueSpec{}
	if s.hasValues {
		x.Values = []ast.Expr{ast.NewIdent("value")}
	}
	for _, n := range s.names {
		if n < 0 {
			x.Names = append(x.Names, nil)
		} else {
			x.Names = append(x.Names, ast.NewIdent(fmt.Sprintf("N%d", n)))
		}
	}
	switch s.kind {
	case 1:
		x.Type = ast.NewIdent("Type")
	case 2:
		x.Type = ast.NewIdent("Other")
	case 3:
		x.Type = ast.NewIdent("local")
	case 4:
		x.Type = &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("Type")}
	case 5:
		x.Type = &ast.StarExpr{X: &ast.IndexExpr{X: ast.NewIdent("Type")}}
	case 6:
		x.Type = ast.NewIdent("_")
	case 7:
		x.Type = ast.NewIdent("Ω")
	case 8:
		x.Type = &ast.StructType{}
	}
	return x
}

func leanValueChoice(constant bool, specs []leanValueSpec) (string, bool, bool) {
	names := map[string]int{}
	last := ""
	valid := false
	for _, s := range specs {
		if s.kind == -2 {
			return "", false, true
		}
		if s.kind == -1 {
			continue
		}
		valid = true
		candidate := ""
		switch s.kind {
		case 0:
			if constant && !s.hasValues {
				candidate = last
			}
		case 1, 5:
			candidate = "Type"
		case 2:
			candidate = "Other"
		case 3:
			candidate = "local"
		case 6:
			candidate = "_"
		case 7:
			candidate = "Ω"
		}
		if candidate != "" {
			names[candidate]++
			if len(names) > 1 {
				return "", true, false
			}
		}
		last = candidate
	}
	for name, freq := range names {
		if freq >= 3*len(specs)/4 {
			return name, valid, false
		}
	}
	return "", valid, false
}

func TestGoLeanReadValue(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_READ_VALUE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	wire := func(s string) string {
		parts := make([]string, len(s))
		for i := range len(s) {
			parts[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(parts, ",")
	}
	run := func(readerMode, mode, kind, docMode, order int, specs ...leanValueSpec) {
		fmt.Fprintf(w, "%d %d %d %d %d %d", strconv.IntSize, readerMode, mode, kind, docMode, order)
		sentinel := &Value{Doc: "sentinel"}
		var r *reader
		var original map[string]*namedType
		if readerMode != 0 {
			r = &reader{mode: Mode(mode), order: order, values: []*Value{sentinel}}
		}
		if readerMode >= 2 {
			original = map[string]*namedType{"sentinel": {name: "sentinel"}}
			r.types = original
		}
		existing := &namedType{name: "Type", values: []*Value{sentinel}}
		if readerMode == 3 {
			original["Type"] = nil
		}
		if readerMode == 4 {
			original["Type"] = existing
		}
		var decl *ast.GenDecl
		if kind >= 0 {
			tok := token.VAR
			if kind == 1 {
				tok = token.CONST
			}
			decl = &ast.GenDecl{Tok: tok}
		}
		var originalDoc *ast.CommentGroup
		switch docMode {
		case 1:
			originalDoc = &ast.CommentGroup{List: []*ast.Comment{{Text: "// value docs"}}}
		case 2:
			originalDoc = &ast.CommentGroup{List: []*ast.Comment{nil}}
		}
		if decl != nil {
			decl.Doc = originalDoc
		}
		for _, s := range specs {
			fmt.Fprintf(w, " -9 %d %d", s.kind, bit(s.hasValues))
			for _, n := range s.names {
				fmt.Fprintf(w, " %d", n)
			}
			if decl != nil {
				decl.Specs = append(decl.Specs, s.make())
			}
		}
		candidate, valid, badScan := leanValueChoice(kind == 1, specs)
		failed := kind < 0 || badScan || valid && readerMode == 0
		route := 0
		inserted := ""
		if !failed && valid && candidate != "" && candidate != "_" && (mode&int(AllDecls) != 0 || ast.IsExported(candidate)) {
			switch {
			case readerMode == 1:
				failed = true
			case candidate == "Type" && readerMode == 3:
			case candidate == "Type" && readerMode == 4:
				route = 1
			default:
				route = 2
				inserted = candidate
			}
		}
		var wantNames []string
		if valid && !failed {
			failed = docMode == 2
			for _, s := range specs {
				if s.kind < 0 {
					failed = true
				}
				for _, n := range s.names {
					if n < 0 {
						failed = true
					} else {
						wantNames = append(wantNames, fmt.Sprintf("N%d", n))
					}
				}
			}
		}
		appendValue := valid && !failed
		actualPanic := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			r.readValue(decl)
			return
		}()
		if actualPanic != failed {
			t.Fatalf("profile kind=%d reader=%d specs=%+v: panic=%v, expected %v", kind, readerMode, specs, actualPanic, failed)
		}
		status := "ok"
		if actualPanic {
			status = "panic"
		}
		insertWire := "-"
		clear := appendValue && mode&int(PreserveAST) == 0
		if decl != nil && ((clear && decl.Doc != nil) || (!clear && decl.Doc != originalDoc)) {
			t.Fatal("unexpected doc pointer update")
		}
		emitted := "-"
		orderWire := "-"
		if r != nil {
			next := order
			if appendValue {
				next++
			}
			if r.order != next {
				t.Fatal("wrong declaration order")
			}
			orderWire = strconv.Itoa(r.order)
			if readerMode >= 2 {
				expectedCount := 1
				if readerMode >= 3 {
					expectedCount++
				}
				if inserted != "" {
					expectedCount++
				}
				if len(r.types) != expectedCount || r.types["sentinel"].name != "sentinel" {
					t.Fatal("unrelated type map entries changed")
				}
				if readerMode == 4 && r.types["Type"] != existing || readerMode == 3 && r.types["Type"] != nil {
					t.Fatal("stored type identity changed")
				}
			}
			var fresh *namedType
			if inserted != "" {
				fresh = r.types[inserted]
				if fresh == nil || fresh != original[inserted] || fresh.name != inserted || fresh.doc != "" || fresh.decl != nil ||
					fresh.isEmbedded || fresh.isStruct || fresh.embedded == nil || fresh.funcs == nil || fresh.methods == nil {
					t.Fatal("new type shape differs")
				}
				insertWire = wire(fresh.name)
			}
			var result *Value
			inspect := func(items []*Value, dst int, old bool) {
				expected := 0
				if old {
					expected++
					if len(items) == 0 || items[0] != sentinel {
						t.Fatal("old value changed")
					}
				}
				if appendValue && route == dst {
					expected++
					if len(items) != expected {
						t.Fatal("wrong appended value count")
					}
					result = items[len(items)-1]
				}
				if len(items) != expected {
					t.Fatal("unexpected value placement")
				}
			}
			inspect(r.values, 0, true)
			if readerMode == 4 {
				inspect(existing.values, 1, true)
			}
			if fresh != nil {
				inspect(fresh.values, 2, false)
			}
			if appendValue {
				wantDoc := ""
				if docMode == 1 {
					wantDoc = "value docs\n"
				}
				if result == nil || result.Decl != decl || result.Doc != wantDoc || result.order != order ||
					len(result.Names) != len(wantNames) || len(wantNames) > 0 && !reflect.DeepEqual(result.Names, wantNames) {
					t.Fatalf("appended value differs: %+v", result)
				}
				names := make([]string, len(result.Names))
				for i, name := range result.Names {
					names[i] = wire(name)
				}
				emitted = fmt.Sprintf("%d:%d:%s:%s", route, result.order, wire(result.Doc), strings.Join(names, "|"))
			}
		}
		fmt.Fprintf(w, "~%s:%s:%d:%s:%s\n", status, insertWire, bit(clear), orderWire, emitted)
	}
	typed := leanValueSpec{kind: 1, names: []int{1, 2}}
	implicit := leanValueSpec{kind: 0, names: []int{3}}
	run(0, 0, -1, 0, 0)
	run(0, 0, 0, 0, 0, leanValueSpec{kind: -1})
	run(0, 0, 0, 1, 0, typed)
	run(1, 0, 0, 1, 0, typed)
	run(2, 0, 1, 1, math.MaxInt, typed, implicit, implicit)
	run(3, 0, 1, 1, math.MinInt, typed, implicit, implicit)
	run(4, int(PreserveAST), 1, 1, 20, typed, implicit, implicit)
	run(2, 0, 0, 1, 1, typed, leanValueSpec{kind: 2})
	run(2, 0, 1, 1, 1, typed, leanValueSpec{kind: -1})
	run(2, 0, 1, 2, 1, typed)
	run(2, int(AllDecls), 0, 1, 1, leanValueSpec{kind: 3})
	run(2, 0, 0, 1, 1, leanValueSpec{kind: 7})
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			specs := make([]leanValueSpec, rng.IntN(10))
			for i := range specs {
				specs[i].kind = rng.IntN(11) - 2
				specs[i].hasValues = rng.IntN(3) == 0
				for range rng.IntN(4) {
					specs[i].names = append(specs[i].names, rng.IntN(20)-1)
				}
			}
			run(rng.IntN(5), rng.IntN(8), rng.IntN(2), rng.IntN(3), int(rng.Uint64()), specs...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
