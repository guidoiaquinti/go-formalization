package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type sortedTypesValue struct {
	token        token.Token
	order, shape int
	name         string
}

type sortedTypesFunc struct {
	name, origin string
	level        int
	decl         bool
	nilEntry     bool
}

type sortedTypesSample struct {
	name           string
	decl           bool
	values         []sortedTypesValue
	funcs, methods []sortedTypesFunc
}

func sortedTypesBytes(raw string) string {
	values := make([]string, len(raw))
	for i := range len(raw) {
		values[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(values, ",")
}

func sortedTypesValueOf(v sortedTypesValue) *Value {
	if v.shape < 0 {
		return nil
	}
	out := &Value{order: v.order}
	if v.shape == 0 {
		return out
	}
	decl := &ast.GenDecl{Tok: v.token}
	switch v.shape {
	case 1:
		decl.Specs = []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(v.name)}}}
	case 2:
		decl.Specs = []ast.Spec{&ast.ImportSpec{}, (*ast.ValueSpec)(nil)}
	case 3:
		decl.Specs = []ast.Spec{&ast.ValueSpec{}}
	}
	out.Decl = decl
	return out
}

func observeSortedTypes(input map[string]*namedType, flag bool) (types []*Type, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return sortedTypes(input, flag), false
}

func sortedTypesIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ",")
}

func TestGoLeanSortedTypes(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_SORTED_TYPES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(input []*sortedTypesSample, allMethods bool) {
		t.Helper()
		var named map[string]*namedType
		if input != nil {
			named = make(map[string]*namedType)
		}
		ids := map[string]int{}
		entries := make([]*namedType, len(input))
		valueIDs := map[*Value]int{}
		funcIDs := map[*Func]int{}
		wantPanic := false
		var row strings.Builder
		writeBytes := func(raw string) {
			for i := range len(raw) {
				fmt.Fprintf(&row, " %d", raw[i])
			}
		}
		flag := func(x bool) int {
			if x {
				return 1
			}
			return 0
		}
		fmt.Fprintf(&row, "%d %d", strconv.IntSize, flag(allMethods))
		for i, sample := range input {
			key := fmt.Sprintf("map-key-%d", len(input)-i)
			fmt.Fprint(&row, " -9")
			if sample == nil {
				named[key] = nil
				wantPanic = true
				fmt.Fprint(&row, " 0")
				continue
			}
			name := &namedType{name: sample.name, doc: fmt.Sprintf("doc-%d", i+1)}
			ids[name.doc] = i + 1
			named[key], entries[i] = name, name
			if sample.decl {
				name.decl = &ast.GenDecl{Tok: token.TYPE}
			}
			fmt.Fprintf(&row, " %d %d %d", i+1, flag(sample.decl), len(name.name))
			writeBytes(name.name)
			writeBytes(name.doc)
			fmt.Fprint(&row, " -8")
			kept, invalid := map[token.Token]int{}, map[token.Token]bool{}
			for j, v := range sample.values {
				value := sortedTypesValueOf(v)
				name.values = append(name.values, value)
				fmt.Fprint(&row, " -7")
				if value == nil {
					fmt.Fprint(&row, " 0")
					wantPanic = true
					continue
				}
				valueIDs[value] = j + 1
				fmt.Fprintf(&row, " %d %d %d %d", j+1, v.token, v.order, v.shape)
				writeBytes(v.name)
				wantPanic = wantPanic || v.shape == 0
				kept[v.token]++
				invalid[v.token] = invalid[v.token] || v.shape == 3
			}
			for _, tok := range []token.Token{token.CONST, token.VAR} {
				wantPanic = wantPanic || (kept[tok] > 1 && invalid[tok])
			}
			makeFuncs := func(profiles []sortedTypesFunc) methodSet {
				fmt.Fprint(&row, " -8")
				set := make(methodSet)
				for j, f := range profiles {
					fmt.Fprint(&row, " -7")
					key := strconv.Itoa(j)
					if f.nilEntry {
						fmt.Fprint(&row, " 0")
						set[key] = nil
						wantPanic = true
						continue
					}
					fn := &Func{Name: f.name, Orig: f.origin, Level: f.level}
					if f.decl {
						fn.Decl = &ast.FuncDecl{}
					}
					set[key], funcIDs[fn] = fn, j+1
					fmt.Fprintf(&row, " %d %d %d %d", j+1, f.level, flag(f.decl), len(f.name))
					writeBytes(f.name)
					writeBytes(f.origin)
				}
				return set
			}
			name.funcs = makeFuncs(sample.funcs)
			name.methods = makeFuncs(sample.methods)
		}
		got, panicked := observeSortedTypes(named, allMethods)
		if panicked != wantPanic {
			t.Fatalf("profile %s: got panic %t, want %t", row.String(), panicked, wantPanic)
		}
		if panicked {
			fmt.Fprintf(out, "%s~panic\n", row.String())
			return
		}
		if got == nil || len(got) != len(input) || cap(got) != len(input) {
			t.Fatal("wrong outer slice nilness, length or capacity")
		}
		seen := map[*Type]bool{}
		perType := make([]string, len(got))
		for i, record := range got {
			if record == nil || seen[record] {
				t.Fatal("missing or reused Type record")
			}
			seen[record] = true
			if i != 0 && got[i-1].Name > record.Name {
				t.Fatal("type names out of order")
			}
			id := ids[record.Doc]
			if id == 0 || perType[id-1] != "" {
				t.Fatal("missing/duplicate type metadata")
			}
			original := entries[id-1]
			if record.Name != original.name || record.Decl != original.decl {
				t.Fatal("type metadata changed")
			}
			valuesWire := func(actual []*Value, tok token.Token) string {
				want := sortedValues(original.values, tok)
				if actual == nil || cap(actual) != len(original.values) || !slices.Equal(actual, want) {
					t.Fatalf("wrong values delegation for type %d and token %v", id, tok)
				}
				for _, slot := range actual[:cap(actual)][len(actual):] {
					if slot != nil {
						t.Fatal("nonzero value spare slot")
					}
				}
				entries := make([]int, len(actual))
				for j, v := range actual {
					entries[j] = valueIDs[v]
				}
				return fmt.Sprintf("%d:%s", cap(actual), sortedTypesIDs(entries))
			}
			funcsWire := func(actual []*Func, from methodSet, all bool) string {
				want := map[*Func]bool{}
				for _, f := range from {
					if f.Decl != nil && (all || f.Level == 0 || !token.IsExported(strings.TrimPrefix(f.Orig, "*"))) {
						want[f] = true
					}
				}
				if actual == nil || cap(actual) != len(from) || len(actual) != len(want) {
					t.Fatal("wrong function slice size or nilness")
				}
				for _, slot := range actual[:cap(actual)][len(actual):] {
					if slot != nil {
						t.Fatal("nonzero function spare slot")
					}
				}
				entries := make([]int, len(actual))
				for j, f := range actual {
					if !want[f] || (j != 0 && actual[j-1].Name > f.Name) {
						t.Fatal("wrong function selection or order")
					}
					delete(want, f)
					entries[j] = funcIDs[f]
				}
				slices.Sort(entries)
				return fmt.Sprintf("%d:%s", cap(actual), sortedTypesIDs(entries))
			}
			declID := 0
			if record.Decl != nil {
				declID = id
			}
			perType[id-1] = strings.Join([]string{
				fmt.Sprintf("%d:%d:%s:%s", id, declID, sortedTypesBytes(record.Name), sortedTypesBytes(record.Doc)),
				valuesWire(record.Consts, token.CONST), valuesWire(record.Vars, token.VAR),
				funcsWire(record.Funcs, original.funcs, true), funcsWire(record.Methods, original.methods, allMethods),
			}, ";")
		}
		fmt.Fprintf(out, "%s~%d@%s\n", row.String(), cap(got), strings.Join(perType, "|"))
	}
	hasMethods := &sortedTypesSample{name: "T", decl: true,
		values: []sortedTypesValue{{token.CONST, 2, 1, "item"}, {token.CONST, -1, 1, "item"}, {token.VAR, 3, 2, ""}},
		funcs:  []sortedTypesFunc{{name: "Factory", origin: "Exported", level: 1, decl: true}},
		methods: []sortedTypesFunc{{"hidden", "Exported", 1, true, false}, {"visible", "*unexported", 1, true, false},
			{"visible", "", 0, true, false}, {"conflict", "", 0, false, false}},
	}
	for _, fixture := range []struct {
		types []*sortedTypesSample
		flag  bool
	}{
		{nil, false}, {[]*sortedTypesSample{}, true},
		{[]*sortedTypesSample{{name: "a"}}, false},
		{[]*sortedTypesSample{hasMethods}, false}, {[]*sortedTypesSample{hasMethods}, true},
		{[]*sortedTypesSample{hasMethods, {name: "T", decl: true}, {name: "A"}}, false},
		{[]*sortedTypesSample{nil, hasMethods}, true},
		{[]*sortedTypesSample{{name: "invalid", values: []sortedTypesValue{{shape: 0}}}}, false},
		{[]*sortedTypesSample{{name: "invalid", methods: []sortedTypesFunc{{nilEntry: true}}}}, false},
		{[]*sortedTypesSample{{name: "invalid", funcs: []sortedTypesFunc{{nilEntry: true}}}}, false},
		{[]*sortedTypesSample{{name: "invalid", values: []sortedTypesValue{{token.CONST, 1, 3, ""}, {token.CONST, 2, 1, ""}}}}, true},
		{[]*sortedTypesSample{{name: "\xff"}, {name: "\x00"}}, true},
	} {
		emit(fixture.types, fixture.flag)
	}
	names := []string{"", "A", "T", "same", "Éclair", "α", "\xff", "\x00"}
	origins := []string{"", "Exported", "*Exported", "unexported", "*local", "Éclair", "**Exported"}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		funcs := func() []sortedTypesFunc {
			out := make([]sortedTypesFunc, random.IntN(6))
			for j := range out {
				out[j] = sortedTypesFunc{names[random.IntN(len(names))], origins[random.IntN(len(origins))],
					random.IntN(4), random.IntN(5) != 0, random.IntN(45) == 0}
			}
			return out
		}
		for range 20000 {
			list := make([]*sortedTypesSample, random.IntN(8))
			for i := range list {
				if random.IntN(40) == 0 {
					continue
				}
				entry := &sortedTypesSample{name: names[random.IntN(len(names))], decl: random.IntN(4) != 0,
					funcs: funcs(), methods: funcs()}
				for range random.IntN(7) {
					n := random.IntN(100)
					shape := 1
					if n < 4 {
						shape = n - 1
					} else if n < 9 {
						shape = 3
					}
					entry.values = append(entry.values, sortedTypesValue{
						[]token.Token{token.CONST, token.VAR, token.ILLEGAL}[random.IntN(3)],
						random.IntN(9) - 4, shape, names[random.IntN(len(names))]})
				}
				list[i] = entry
			}
			emit(list, random.IntN(2) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
