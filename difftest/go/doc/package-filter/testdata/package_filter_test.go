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

type packageFilterGroup struct {
	length int
	names  []int // negative denotes a nil value or function pointer
}

type packageFilterType struct {
	decl   int // negative denotes a nil declaration
	groups [4]packageFilterGroup
}

type packageFilterFixture struct {
	present, callback   bool
	consts, vars, funcs packageFilterGroup
	types               []*packageFilterType
	typeLength          int
}

type packageFilterSnapshot struct {
	length int
	ids    []int
}

func (s packageFilterSnapshot) wire() string {
	if s.ids == nil {
		return "0:nil"
	}
	return strconv.Itoa(s.length) + ":" + packageFilterInts(s.ids)
}

func packageFilterInts(input []int) string {
	output := make([]string, len(input))
	for i, value := range input {
		output[i] = strconv.Itoa(value)
	}
	return strings.Join(output, ",")
}

func packageFilterInitial(group packageFilterGroup) packageFilterSnapshot {
	var ids []int
	if group.names != nil {
		ids = make([]int, len(group.names))
		for i, name := range group.names {
			if name >= 0 {
				ids[i] = i + 1
			}
		}
	}
	return packageFilterSnapshot{group.length, ids}
}

// expectedPackageFilter calculates the completed prefix of helpers and its
// callback trace using fixture names, without calling the Go filters.
func expectedPackageFilter(f packageFilterFixture) string {
	if !f.present {
		return "panic@nil@"
	}
	var calls []int
	decide := func(name int) (bool, bool) {
		if name < 0 || !f.callback {
			return false, false
		}
		calls = append(calls, name)
		return name%3 == 1, name%3 != 2
	}
	compact := func(group packageFilterGroup) (packageFilterSnapshot, bool) {
		out := packageFilterInitial(group)
		var accepted []int
		for i, name := range group.names[:group.length] {
			keep, ok := decide(name)
			if !ok {
				copy(out.ids, accepted)
				return out, false
			}
			if keep {
				accepted = append(accepted, i+1)
			}
		}
		copy(out.ids, accepted)
		out.length = len(accepted)
		return out, true
	}

	c := packageFilterInitial(f.consts)
	v := packageFilterInitial(f.vars)
	fn := packageFilterInitial(f.funcs)
	var ids []int
	if f.types != nil {
		ids = make([]int, len(f.types))
		for i, typ := range f.types {
			if typ != nil {
				ids[i] = i + 1
			}
		}
	}
	types := packageFilterSnapshot{f.typeLength, ids}
	nested := make([][4]packageFilterSnapshot, f.typeLength)
	for i, typ := range f.types[:f.typeLength] {
		if typ != nil {
			for j, group := range typ.groups {
				nested[i][j] = packageFilterInitial(group)
			}
		}
	}

	c, ok := compact(f.consts)
	if ok {
		v, ok = compact(f.vars)
	}
	if ok {
		var selected []int
		for i, typ := range f.types[:f.typeLength] {
			if typ == nil {
				ok = false
				break
			}
			keep, parsed := decide(typ.decl)
			ok = parsed
			if !ok {
				break
			}
			if !keep {
				for j, group := range typ.groups {
					nested[i][j], ok = compact(group)
					if !ok {
						break
					}
					keep = keep || nested[i][j].length != 0
				}
			}
			if !ok {
				break
			}
			if keep {
				selected = append(selected, i+1)
			}
		}
		copy(types.ids, selected)
		if ok {
			types.length = len(selected)
		}
	}
	if ok {
		fn, ok = compact(f.funcs)
	}
	status, docText := "ok", "empty"
	if !ok {
		status, docText = "panic", "doc"
	}
	members := make([]string, len(nested))
	for i, group := range nested {
		if f.types[i] == nil {
			members[i] = "nil"
		} else {
			members[i] = strings.Join([]string{group[0].wire(), group[1].wire(), group[2].wire(), group[3].wire()}, ";")
		}
	}
	return status + "@" + strings.Join([]string{c.wire(), v.wire(), types.wire(), fn.wire()}, ";") +
		"@" + strings.Join(members, "|") + "@" + docText + "@" + packageFilterInts(calls)
}

func packageFilterValueDecl(name int) *ast.GenDecl {
	if name < 0 {
		return nil
	}
	return &ast.GenDecl{Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(string([]byte{byte(name)}))}}}}
}

func makePackageFilterGroup[T comparable](input packageFilterGroup, makeEntry func(int) T, ids map[T]int) []T {
	if input.names == nil {
		return nil
	}
	out := make([]T, len(input.names))
	for i, name := range input.names {
		if name >= 0 {
			out[i] = makeEntry(name)
			ids[out[i]] = i + 1
		}
	}
	return out[:input.length]
}

func observedPackageGroup[T comparable](t *testing.T, before, after []T, ids map[T]int) string {
	t.Helper()
	if (before == nil) != (after == nil) || cap(before) != cap(after) ||
		(cap(before) > 0 && &before[:cap(before)][0] != &after[:cap(after)][0]) {
		t.Fatal("filter changed slice backing, capacity, or nilness")
	}
	if after == nil {
		return "0:nil"
	}
	backing := after[:cap(after)]
	positions := make([]int, len(backing))
	for i, value := range backing {
		positions[i] = ids[value]
	}
	return (packageFilterSnapshot{len(after), positions}).wire()
}

func callPackageFilter(pkg *Package, filter Filter) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	pkg.Filter(filter)
	return false
}

func observedPackageFilter(t *testing.T, input packageFilterFixture) string {
	t.Helper()
	var filter Filter
	var calls []int
	if input.callback {
		filter = func(name string) bool {
			if len(name) != 1 {
				t.Fatalf("unexpected callback name %q", name)
			}
			calls = append(calls, int(name[0]))
			if name[0]%3 == 2 {
				panic("filter callback stopped")
			}
			return name[0]%3 == 1
		}
	}
	if !input.present {
		if !callPackageFilter(nil, filter) || len(calls) != 0 {
			t.Fatal("nil Package.Filter must panic before callbacks")
		}
		return "panic@nil@"
	}
	valueIDs := map[*Value]int{}
	funcIDs := map[*Func]int{}
	typeIDs := map[*Type]int{}
	values := func(input packageFilterGroup) []*Value {
		return makePackageFilterGroup(input, func(name int) *Value {
			return &Value{Decl: packageFilterValueDecl(name)}
		}, valueIDs)
	}
	funcs := func(input packageFilterGroup) []*Func {
		return makePackageFilterGroup(input, func(name int) *Func {
			return &Func{Name: string([]byte{byte(name)})}
		}, funcIDs)
	}
	pkg := &Package{Name: "sentinel", ImportPath: "example.org/doc", Doc: "doc",
		Consts: values(input.consts), Vars: values(input.vars), Funcs: funcs(input.funcs)}
	if input.types != nil {
		types := make([]*Type, len(input.types))
		for i, source := range input.types {
			if source != nil {
				types[i] = &Type{Decl: packageFilterValueDecl(source.decl),
					Consts: values(source.groups[0]), Vars: values(source.groups[1]),
					Funcs: funcs(source.groups[2]), Methods: funcs(source.groups[3])}
				typeIDs[types[i]] = i + 1
			}
		}
		pkg.Types = types[:input.typeLength]
	}
	c, v, types, f := pkg.Consts, pkg.Vars, pkg.Types, pkg.Funcs
	original := slices.Clone(types)
	type members struct {
		c, v []*Value
		f, m []*Func
	}
	inner := make([]members, len(original))
	for i, typ := range original {
		if typ != nil {
			inner[i] = members{typ.Consts, typ.Vars, typ.Funcs, typ.Methods}
		}
	}
	status := "ok"
	if callPackageFilter(pkg, filter) {
		status = "panic"
	}
	if pkg.Name != "sentinel" || pkg.ImportPath != "example.org/doc" || (pkg.Doc != "" && pkg.Doc != "doc") {
		t.Fatal("filter changed package metadata unexpectedly")
	}
	docText := "doc"
	if pkg.Doc == "" {
		docText = "empty"
	}
	groups := strings.Join([]string{
		observedPackageGroup(t, c, pkg.Consts, valueIDs),
		observedPackageGroup(t, v, pkg.Vars, valueIDs),
		observedPackageGroup(t, types, pkg.Types, typeIDs),
		observedPackageGroup(t, f, pkg.Funcs, funcIDs),
	}, ";")
	nested := make([]string, len(original))
	for i, typ := range original {
		nested[i] = "nil"
		if typ != nil {
			nested[i] = strings.Join([]string{
				observedPackageGroup(t, inner[i].c, typ.Consts, valueIDs),
				observedPackageGroup(t, inner[i].v, typ.Vars, valueIDs),
				observedPackageGroup(t, inner[i].f, typ.Funcs, funcIDs),
				observedPackageGroup(t, inner[i].m, typ.Methods, funcIDs),
			}, ";")
		}
	}
	return status + "@" + groups + "@" + strings.Join(nested, "|") + "@" + docText + "@" + packageFilterInts(calls)
}

func TestGoLeanPackageFilter(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_PACKAGE_FILTER_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(input packageFilterFixture) {
		t.Helper()
		var row strings.Builder
		present, callback := 0, 0
		if input.present {
			present = 1
		}
		if input.callback {
			callback = 1
		}
		fmt.Fprintf(&row, "%d %d", present, callback)
		group := func(profile packageFilterGroup) {
			if profile.names == nil {
				fmt.Fprint(&row, " -2")
				return
			}
			fmt.Fprintf(&row, " %d", profile.length)
			for _, name := range profile.names {
				fmt.Fprintf(&row, " %d", name)
			}
		}
		fmt.Fprint(&row, " -6")
		group(input.consts)
		fmt.Fprint(&row, " -6")
		group(input.vars)
		fmt.Fprint(&row, " -6")
		if input.types == nil {
			fmt.Fprint(&row, " -2")
		} else {
			fmt.Fprintf(&row, " %d", input.typeLength)
			for _, typ := range input.types {
				fmt.Fprint(&row, " -5")
				if typ == nil {
					fmt.Fprint(&row, " -1")
					continue
				}
				fmt.Fprintf(&row, " %d", typ.decl)
				for _, member := range typ.groups {
					fmt.Fprint(&row, " -4")
					group(member)
				}
			}
		}
		fmt.Fprint(&row, " -6")
		group(input.funcs)
		want := expectedPackageFilter(input)
		if got := observedPackageFilter(t, input); got != want {
			t.Fatalf("profile %s: got %q, want %q", row.String(), got, want)
		}
		fmt.Fprintf(out, "%s~%s\n", row.String(), want)
	}
	plain := packageFilterGroup{2, []int{0, 1, 200}}
	fail := packageFilterGroup{3, []int{0, 1, 2}}
	nested := &packageFilterType{decl: 0, groups: [4]packageFilterGroup{plain, plain, plain, plain}}
	failNested := &packageFilterType{decl: 0, groups: [4]packageFilterGroup{plain, fail, plain, plain}}
	hit := &packageFilterType{decl: 1, groups: [4]packageFilterGroup{fail, fail, fail, fail}}
	for _, fixture := range []packageFilterFixture{
		{},
		{present: true},
		{present: true, callback: true, types: []*packageFilterType{}},
		{present: true, callback: true, consts: fail, vars: plain},
		{present: true, callback: true, consts: plain, vars: fail, types: []*packageFilterType{nested}, typeLength: 1},
		{present: true, callback: true, consts: plain, vars: plain, types: []*packageFilterType{failNested}, typeLength: 1},
		{present: true, callback: true, consts: plain, vars: plain, types: []*packageFilterType{nested}, typeLength: 1, funcs: fail},
		{present: true, callback: true, consts: plain, vars: plain, types: []*packageFilterType{nested, hit}, typeLength: 2, funcs: plain},
		{present: true, callback: true, types: []*packageFilterType{nil, hit}, typeLength: 2},
		{present: true, types: []*packageFilterType{hit}, typeLength: 1},
		{present: true, callback: true, types: []*packageFilterType{{decl: -1}, hit}, typeLength: 2},
		{present: true, callback: true, consts: packageFilterGroup{0, []int{-1}}, vars: packageFilterGroup{0, []int{}}, types: []*packageFilterType{hit}},
	} {
		emit(fixture)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		group := func() packageFilterGroup {
			if random.IntN(4) == 0 {
				return packageFilterGroup{}
			}
			names := make([]int, random.IntN(6))
			for i := range names {
				names[i] = random.IntN(257) - 1
			}
			return packageFilterGroup{random.IntN(len(names) + 1), names}
		}
		for range 20000 {
			input := packageFilterFixture{present: random.IntN(20) != 0, callback: random.IntN(8) != 0,
				consts: group(), vars: group(), funcs: group()}
			if random.IntN(4) != 0 {
				input.types = make([]*packageFilterType, random.IntN(5))
				input.typeLength = random.IntN(len(input.types) + 1)
				for i := range input.types {
					if random.IntN(12) == 0 {
						continue
					}
					input.types[i] = &packageFilterType{random.IntN(257) - 1, [4]packageFilterGroup{group(), group(), group(), group()}}
				}
			}
			emit(input)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
