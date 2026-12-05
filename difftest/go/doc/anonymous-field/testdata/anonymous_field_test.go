package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanAnonymousField(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_ANONYMOUS_FIELD_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	renderName := func(name string) string {
		parts := make([]string, len(name))
		for i := range len(name) {
			parts[i] = fmt.Sprint(name[i])
		}
		return strings.Join(parts, ",")
	}
	run := func(readerMode, parentMode, base int, name string, wrappers ...int) {
		fmt.Fprintf(w, "%d %d %d", readerMode, parentMode, base)
		var field ast.Expr
		switch base {
		case 0:
			field = ast.NewIdent(name)
		case 1:
			field = &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent(name)}
		case 2:
			field = &ast.SelectorExpr{X: &ast.ParenExpr{X: ast.NewIdent("pkg")}, Sel: ast.NewIdent(name)}
		case 3:
			field = &ast.StructType{}
		}
		for _, kind := range wrappers {
			fmt.Fprintf(w, " %d", kind)
			switch kind {
			case 0:
				field = &ast.StarExpr{X: field}
			case 1:
				field = &ast.ParenExpr{X: field}
			case 2:
				field = &ast.IndexExpr{X: field}
			case 3:
				field = &ast.IndexListExpr{X: field}
			}
		}
		fmt.Fprint(w, " -1")
		for i := range len(name) {
			fmt.Fprintf(w, " %d", name[i])
		}
		sentinel := &namedType{name: "sentinel"}
		unrelated := name + "\xff"
		var r *reader
		var original map[string]*namedType
		if readerMode != 0 {
			r = new(reader)
		}
		if readerMode >= 2 {
			original = map[string]*namedType{unrelated: sentinel}
			r.types = original
		}
		existing := &namedType{name: name}
		if readerMode == 3 {
			r.types[name] = nil
		}
		if readerMode >= 4 {
			r.types[name] = existing
		}
		var parent *namedType
		var priorEdge embeddedSet
		if parentMode != 0 {
			parent = new(namedType)
			if readerMode == 5 {
				parent = existing
			}
			if parentMode == 2 {
				priorEdge = embeddedSet{sentinel: true}
				parent.embedded = priorEdge
			}
		}
		wantName := ""
		if base == 0 || base == 1 {
			wantName = name
		}
		pointers := len(wrappers) > 0 && wrappers[len(wrappers)-1] == 0
		lookup := parent != nil && base != 1 && wantName != "" && wantName != "_"
		marked := lookup && readerMode >= 2 && readerMode != 3
		inserted := marked && readerMode == 2
		edge := marked && parentMode == 2
		wantPanic := lookup && (readerMode <= 1 || marked && !edge)
		gotName := ""
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotName = r.recordAnonymousField(parent, field)
			return
		}()
		if failed != wantPanic || !failed && gotName != wantName {
			t.Fatalf("got name=%q panic=%v, expected %q/%v", gotName, failed, wantName, wantPanic)
		}
		id := "-"
		actualInsert := "-"
		var resolved *namedType
		if readerMode >= 2 {
			got, found := r.types[name]
			wantFound := readerMode >= 3 || inserted
			if found != wantFound || r.types[unrelated] != sentinel || len(r.types) != 1+map[bool]int{true: 1}[wantFound] {
				t.Fatal("type map update or unrelated entry differs")
			}
			if readerMode >= 4 && got != existing || readerMode == 3 && got != nil {
				t.Fatal("pre-existing type identity changed")
			}
			if inserted {
				if original[name] != got || got == nil || got == existing || got.name != name || got.decl != nil || got.doc != "" ||
					got.isStruct || got.embedded == nil || got.funcs == nil || got.methods == nil || got.values != nil {
					t.Fatal("new type shape or live reader map differs")
				}
				actualInsert = "2"
			}
			resolved = got
			if (got != nil && got.isEmbedded) != marked || sentinel.isEmbedded {
				t.Fatal("marked type differs")
			}
			if marked {
				id = "1"
				if inserted {
					id = "2"
				}
			}
		}
		actualEdge := "-"
		if parentMode == 2 {
			ptr, found := parent.embedded[resolved]
			if found != edge || found && ptr != pointers || !parent.embedded[sentinel] || len(priorEdge) != 1+map[bool]int{true: 1}[edge] {
				t.Fatal("parent edge or old edge differs")
			}
			if edge {
				bit := "0"
				if ptr {
					bit = "1"
				}
				actualEdge = id + "," + bit
			}
		}
		wireName := "-"
		if !failed {
			wireName = renderName(gotName)
		}
		fmt.Fprintf(w, "~%s:%s:%s:%s\n", wireName, actualInsert, id, actualEdge)
	}
	run(0, 0, 0, "T")
	run(0, 2, 1, "Type", 0)
	run(1, 2, 0, "_")
	run(0, 1, 4, "")
	run(2, 2, 0, "T", 3, 0)
	run(2, 1, 0, "T")
	run(3, 2, 0, "T", 0)
	run(4, 2, 0, "T", 0, 1)
	run(5, 2, 0, "\xff", 2, 0)
	run(4, 2, 2, "T")
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			names := []string{"", "_", "T", "int", "Тип", "\xff\x00"}
			name := names[rng.IntN(len(names))]
			if rng.IntN(2) == 0 {
				raw := make([]byte, rng.IntN(10))
				for i := range raw {
					raw[i] = byte(rng.Uint32())
				}
				name = string(raw)
			}
			wrappers := make([]int, rng.IntN(7))
			for i := range wrappers {
				wrappers[i] = rng.IntN(4)
			}
			run(rng.IntN(6), rng.IntN(3), rng.IntN(5), name, wrappers...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
