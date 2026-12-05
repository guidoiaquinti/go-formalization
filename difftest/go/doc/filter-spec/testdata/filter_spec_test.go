package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFilterSpec(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_SPEC_ROWS"))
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
	wire := func(values []int) string {
		parts := make([]string, len(values))
		for i, v := range values {
			parts[i] = strconv.Itoa(v)
		}
		return strings.Join(parts, ",")
	}
	choices := []string{"T", "Ω", "hidden", "int", "append", "true", "_", "", "\xff"}
	run := func(mode, kind, nameTag, typMode, rhsLength, nameLength int, rhsKinds, nameKinds []int) {
		fmt.Fprintf(w, "%d %d %d %d %d %d", mode, kind, nameTag, typMode, rhsLength, nameLength)
		for _, kind := range rhsKinds {
			fmt.Fprintf(w, " %d", kind)
		}
		fmt.Fprint(w, " -9")
		for _, kind := range nameKinds {
			fmt.Fprintf(w, " %d", kind)
		}
		name := ""
		if nameTag >= 0 {
			name = choices[nameTag]
		}
		visible := func(tag int) bool { return tag == 0 || tag == 1 }
		var r *reader
		var originalTypes map[string]*namedType
		if mode > 0 {
			r = &reader{shadowedPredecl: map[string]bool{"sentinel": true}}
		}
		known := &namedType{name: name, embedded: make(embeddedSet)}
		if mode >= 2 {
			originalTypes = map[string]*namedType{}
			r.types = originalTypes
		}
		if mode == 3 {
			originalTypes[name] = nil
		}
		if mode == 4 {
			originalTypes[name] = known
		}
		var nested *ast.StructType
		var typ ast.Expr
		switch typMode {
		case 1:
			nested = &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
				{Names: []*ast.Ident{ast.NewIdent("private")}, Type: ast.NewIdent("int")},
				{Type: ast.NewIdent("Emb")},
			}}}
			typ = nested
		case 2:
			typ = (*ast.ParenExpr)(nil)
		case 3:
			typ = ast.NewIdent("Basic")
		}
		var rhs []ast.Expr
		var names []*ast.Ident
		ids := map[ast.Expr]int{nil: 0, (*ast.KeyValueExpr)(nil): 100}
		nameIDs := map[*ast.Ident]int{nil: 0, underscore: 999}
		if len(rhsKinds) > 0 {
			rhs = make([]ast.Expr, len(rhsKinds))
			for i, kind := range rhsKinds {
				var expr ast.Expr
				value := &ast.BasicLit{Value: "1"}
				switch kind {
				case 0:
					expr = value
				case 1:
					expr = &ast.KeyValueExpr{Key: ast.NewIdent("A"), Value: value}
				case 2:
					expr = &ast.KeyValueExpr{Key: ast.NewIdent("a"), Value: value}
				case 3:
					expr = &ast.KeyValueExpr{Key: (*ast.Ident)(nil), Value: value}
				case 4:
					expr = (*ast.KeyValueExpr)(nil)
				}
				rhs[i] = expr
				if kind < 4 {
					ids[expr] = i + 1
				}
			}
		}
		if len(nameKinds) > 0 {
			names = make([]*ast.Ident, len(nameKinds))
			for i, tag := range nameKinds {
				if tag >= 0 {
					ident := ast.NewIdent(choices[tag])
					names[i] = ident
					nameIDs[ident] = i + 1
				}
			}
		}
		preservedParams := &ast.FieldList{List: []*ast.Field{{Type: &ast.StructType{Fields: &ast.FieldList{
			List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("private")}}}}}}}}
		var spec ast.Spec
		var value *ast.ValueSpec
		var typeSpec *ast.TypeSpec
		switch kind {
		case 0:
			spec = (*ast.ImportSpec)(nil)
		case 2:
			value = &ast.ValueSpec{Names: names[:nameLength], Values: rhs[:rhsLength], Type: typ}
			spec = value
		case 3:
			spec = (*ast.ValueSpec)(nil)
		case 4:
			typeSpec = &ast.TypeSpec{Type: typ, TypeParams: preservedParams}
			if nameTag >= 0 {
				typeSpec.Name = ast.NewIdent(name)
			}
			spec = typeSpec
		case 5:
			spec = (*ast.TypeSpec)(nil)
		}
		oldRhs, oldNames := slices.Clone(rhs), slices.Clone(names)
		wantRhs, wantNames := slices.Clone(rhs), slices.Clone(names)
		wantRhsLen, wantNamesLen := rhsLength, nameLength
		failed, keep := false, kind == 0
		inserted, shadowed, filterCalled := false, false, false
		ownerID := 0
		switch kind {
		case 2:
			cursor := 0
			for i, element := range rhsKinds[:rhsLength] {
				if element == 3 || element == 4 {
					failed = true
					break
				}
				if element != 2 {
					wantRhs[cursor] = oldRhs[i]
					cursor++
				}
			}
			if !failed {
				wantRhsLen = cursor
				cursor = 0
				compact := wantRhsLen == 0 && typMode != 0
				for i, tag := range nameKinds[:nameLength] {
					if tag < 0 {
						failed = true
						break
					}
					if visible(tag) {
						keep = true
						if compact {
							wantNames[cursor] = oldNames[i]
							cursor++
						}
					} else if !compact {
						wantNames[i] = underscore
					}
				}
				if !failed {
					if compact {
						wantNamesLen = cursor
					}
					filterCalled = keep
				}
			}
		case 3, 5:
			failed = true
		case 4:
			switch {
			case nameTag < 0:
				failed = true
			case visible(nameTag):
				if mode < 2 {
					failed = true
				} else {
					keep = true
					filterCalled = true
					if mode == 2 {
						inserted = true
						ownerID = 2
					}
					if mode == 4 {
						ownerID = 1
					}
				}
			case nameTag >= 3 && nameTag <= 5:
				if mode == 0 {
					failed = true
				} else {
					shadowed = true
				}
			}
		}
		if filterCalled && typMode == 2 {
			failed = true
		}
		gotKeep := false
		panicked := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotKeep = r.filterSpec(spec)
			return
		}()
		if panicked != failed || !failed && gotKeep != keep {
			t.Fatalf("mode=%d kind=%d panic=%v/%v keep=%v/%v", mode, kind, panicked, failed, gotKeep, keep)
		}
		rhsWire, namesWire := "-", "-"
		if value != nil {
			if !slices.Equal(rhs, wantRhs) || !slices.Equal(names, wantNames) || len(value.Values) != wantRhsLen ||
				len(value.Names) != wantNamesLen || cap(value.Values) != cap(rhs) || cap(value.Names) != cap(names) || value.Type != typ {
				t.Fatal("value spec changes differ")
			}
			if (value.Values == nil) != (rhs == nil) || (value.Names == nil) != (names == nil) ||
				cap(rhs) > 0 && &value.Values[:cap(rhs)][0] != &rhs[0] ||
				cap(names) > 0 && &value.Names[:cap(names)][0] != &names[0] {
				t.Fatal("backing aliases differ")
			}
			rWire, nWire := "nil", "nil"
			if rhs != nil {
				v := make([]int, len(rhs))
				for i, expr := range rhs {
					v[i] = ids[expr]
				}
				rWire = wire(v)
			}
			if names != nil {
				v := make([]int, len(names))
				for i, name := range names {
					v[i] = nameIDs[name]
				}
				nWire = wire(v)
			}
			rhsWire = fmt.Sprintf("%d,%s", len(value.Values), rWire)
			namesWire = fmt.Sprintf("%d,%s", len(value.Names), nWire)
		}
		filtered := nested != nil && nested.Incomplete
		if filtered != (filterCalled && typMode == 1) {
			t.Fatal("unexpected recursive type filtering")
		}
		if typeSpec != nil && (typeSpec.TypeParams != preservedParams || typeSpec.Type != typ ||
			preservedParams.List[0].Type.(*ast.StructType).Incomplete) {
			t.Fatal("type parameters were filtered")
		}
		edgeWire := "-"
		if mode > 0 {
			if !r.shadowedPredecl["sentinel"] || r.shadowedPredecl[name] != shadowed {
				t.Fatal("shadowed map differs")
			}
		}
		if mode >= 2 {
			wantCount := 0
			if mode >= 3 || inserted {
				wantCount++
			}
			if filtered && ownerID != 0 {
				wantCount++
			}
			if len(r.types) != wantCount {
				t.Fatal("type map entry count differs")
			}
			if inserted {
				owner := r.types[name]
				if owner == nil || owner == known || owner.decl != nil || owner.isStruct || owner.embedded == nil || owner.funcs == nil || owner.methods == nil {
					t.Fatal("new type owner differs")
				}
			} else if mode == 4 && r.types[name] != known {
				t.Fatal("existing owner identity changed")
			}
			if filtered && ownerID != 0 {
				emb := r.types["Emb"]
				ptr, found := r.types[name].embedded[emb]
				if emb == nil || !emb.isEmbedded || !found || ptr {
					t.Fatal("wrong parent embedding")
				}
				edgeWire = strconv.Itoa(ownerID)
			}
		}
		status := "drop"
		if panicked {
			status = "panic"
		} else if gotKeep {
			status = "keep"
		}
		fmt.Fprintf(w, "~%s:%s:%s:%d:%d:%d:%s\n", status, rhsWire, namesWire, bit(inserted), bit(shadowed), bit(filtered), edgeWire)
	}
	run(0, 0, 0, 0, 0, 0, nil, nil)
	run(0, 1, 1, 0, 0, 0, nil, nil)
	run(0, 3, -1, 0, 0, 0, nil, nil)
	run(0, 5, -1, 0, 0, 0, nil, nil)
	run(0, 2, 0, 1, 1, 2, []int{2, 0}, []int{2, 0, 1})
	run(0, 2, 0, 1, 2, 3, []int{2, 0}, []int{0, 2, 1})
	run(0, 2, 0, 0, 0, 3, nil, []int{2, 0, -1})
	run(0, 2, 0, 1, 3, 1, []int{2, 0, 3}, []int{0})
	run(2, 4, 0, 2, 0, 0, nil, nil)
	run(4, 4, 1, 1, 0, 0, nil, nil)
	run(3, 4, 0, 1, 0, 0, nil, nil)
	run(1, 4, 4, 1, 0, 0, nil, nil)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			rhs := make([]int, rng.IntN(7))
			for i := range rhs {
				rhs[i] = rng.IntN(6)
			}
			names := make([]int, rng.IntN(7))
			for i := range names {
				names[i] = rng.IntN(len(choices)+1) - 1
			}
			kind := 2
			if rng.IntN(3) == 0 {
				kind = rng.IntN(6)
			}
			run(rng.IntN(5), kind, rng.IntN(len(choices)+1)-1, rng.IntN(4),
				rng.IntN(len(rhs)+1), rng.IntN(len(names)+1), rhs, names)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
