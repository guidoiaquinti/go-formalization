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

type valueVisit struct {
	name    string
	reply   int // -1 panics, 0 rejects, and 1 accepts
	invalid bool
}

type valueSample struct {
	value  *Value
	visits []valueVisit
}

func valueIdent(visit valueVisit) *ast.Ident {
	if visit.invalid {
		return nil
	}
	return ast.NewIdent(visit.name)
}

func valueSpec(names ...valueVisit) *ast.ValueSpec {
	idents := make([]*ast.Ident, len(names))
	for i, name := range names {
		idents[i] = valueIdent(name)
	}
	return &ast.ValueSpec{Names: idents}
}

func createValue(kind int, names ...valueVisit) valueSample {
	switch kind {
	case 0:
		return valueSample{}
	case 1:
		return valueSample{&Value{}, []valueVisit{{invalid: true}}}
	case 2:
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: []ast.Spec{nil, &ast.ImportSpec{}}}}, nil}
	case 3:
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: []ast.Spec{valueSpec(names...)}}}, names}
	case 4, 5:
		fields := &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("Embedded")}}}
		for _, name := range names[1:] {
			fields.List = append(fields.List, &ast.Field{Names: []*ast.Ident{valueIdent(name)}})
		}
		var typ ast.Expr = &ast.StructType{Fields: fields}
		if kind == 5 {
			typ = &ast.InterfaceType{Methods: fields}
		}
		spec := &ast.TypeSpec{Name: valueIdent(names[0]), Type: typ,
			TypeParams: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("ignored")}}}}}
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: []ast.Spec{spec}}}, names}
	case 6:
		spec := &ast.TypeSpec{Name: valueIdent(names[0]), Type: &ast.StructType{Fields: &ast.FieldList{
			List: []*ast.Field{nil},
		}}}
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: []ast.Spec{spec}}}, []valueVisit{names[0], {invalid: true}}}
	case 7:
		specs := []ast.Spec{valueSpec(names[0]), (*ast.ValueSpec)(nil), valueSpec(names[1:]...)}
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: specs}}, []valueVisit{names[0], {invalid: true}}}
	default:
		specs := []ast.Spec{valueSpec(names[0]), &ast.ImportSpec{}, valueSpec(names[1:]...)}
		return valueSample{&Value{Decl: &ast.GenDecl{Specs: specs}}, names}
	}
}

func observeFilterValues(view []*Value, filter Filter) (result []*Value, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return filterValues(view, filter), false
}

func TestGoLeanFilterValues(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_VALUES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(samples []valueSample, length int, callback bool) {
		t.Helper()
		var backing []*Value
		if samples != nil {
			backing = make([]*Value, len(samples))
		}
		ids := map[*Value]int{nil: 0}
		for i, sample := range samples {
			if _, exists := ids[sample.value]; !exists {
				ids[sample.value] = i + 1
			}
			backing[i] = sample.value
		}
		original := slices.Clone(backing)
		type expectedCall struct {
			valueVisit
			writes int
		}
		var visits []expectedCall
		var selected []*Value
		wantPanic := false
	scan:
		for _, sample := range samples[:length] {
			if sample.value == nil {
				wantPanic = true
				break
			}
			for _, visit := range sample.visits {
				if visit.invalid || !callback {
					wantPanic = true
					break scan
				}
				visits = append(visits, expectedCall{visit, len(selected)})
				if visit.reply < 0 {
					wantPanic = true
					break scan
				}
				if visit.reply == 1 {
					selected = append(selected, sample.value)
					break
				}
			}
		}
		var filter Filter
		calls := 0
		if callback {
			filter = func(name string) bool {
				if calls >= len(visits) {
					t.Fatalf("unexpected callback %d with name %q", calls, name)
				}
				want := visits[calls]
				if name != want.name {
					t.Fatalf("callback %d: got name %q, want %q", calls, name, want.name)
				}
				if !slices.Equal(backing[:want.writes], selected[:want.writes]) ||
					!slices.Equal(backing[want.writes:], original[want.writes:]) {
					t.Fatalf("wrong backing before callback %d", calls)
				}
				calls++
				if want.reply < 0 {
					panic("filter callback stopped")
				}
				return want.reply == 1
			}
		}
		result, panicked := observeFilterValues(backing[:length], filter)
		if panicked != wantPanic || calls != len(visits) ||
			!slices.Equal(backing[:len(selected)], selected) ||
			!slices.Equal(backing[len(selected):], original[len(selected):]) {
			t.Fatalf("filterValues panic %t/%t, calls %d/%d, backing %v", panicked, wantPanic, calls, len(visits), backing)
		}
		if !panicked {
			if (result == nil) != (backing == nil) || cap(result) != cap(backing) || !slices.Equal(result, selected) {
				t.Fatal("filterValues returned wrong slice view")
			}
			if cap(result) > 0 && &result[:cap(result)][0] != &backing[0] {
				t.Fatal("filterValues returned different backing storage")
			}
		}
		flag := func(x bool) int {
			if x {
				return 1
			}
			return 0
		}
		var input strings.Builder
		fmt.Fprintf(&input, "%d %d %d %d", flag(samples != nil), length, flag(callback), len(samples))
		for _, sample := range samples {
			fmt.Fprintf(&input, " %d", ids[sample.value])
			if sample.value == nil {
				continue
			}
			fmt.Fprintf(&input, " %d", len(sample.visits))
			for _, visit := range sample.visits {
				if visit.invalid {
					fmt.Fprint(&input, " -1")
					continue
				}
				fmt.Fprintf(&input, " %d %d", len(visit.name), visit.reply)
				for i := range len(visit.name) {
					fmt.Fprintf(&input, " %d", visit.name[i])
				}
			}
		}
		count := "panic"
		if !wantPanic {
			count = strconv.Itoa(len(selected))
		}
		backingWire := "nil"
		if samples != nil {
			tags := make([]string, len(backing))
			for i, value := range backing {
				tags[i] = strconv.Itoa(ids[value])
			}
			backingWire = strings.Join(tags, ",")
		}
		callWire := make([]string, len(visits))
		for i, visit := range visits {
			raw := make([]string, len(visit.name))
			for j := range len(visit.name) {
				raw[j] = strconv.Itoa(int(visit.name[j]))
			}
			callWire[i] = strconv.Itoa(len(raw)) + ":" + strings.Join(raw, ",")
		}
		fmt.Fprintf(out, "%s~%s:%s@%s\n", input.String(), count, backingWire, strings.Join(callWire, "|"))
	}

	keep := valueVisit{name: "accepted", reply: 1}
	reject := valueVisit{name: "rejected"}
	fail := valueVisit{name: "\xff\x00", reply: -1}
	absent := valueVisit{invalid: true}
	x := createValue(4, reject, keep, fail)
	y := createValue(5, reject, reject, keep)
	emit(nil, 0, false)
	emit([]valueSample{}, 0, true)
	emit([]valueSample{x}, 0, false)
	emit([]valueSample{createValue(2), createValue(3, keep)}, 1, false)
	emit([]valueSample{createValue(2), createValue(3, keep)}, 2, false)
	emit([]valueSample{createValue(3, reject), x, y, x, createValue(3, fail)}, 4, true)
	emit([]valueSample{createValue(3, reject), x, createValue(3, reject, fail), y}, 4, true)
	emit([]valueSample{createValue(3, reject), x, {}, y}, 4, true)
	emit([]valueSample{createValue(1), x}, 2, true)
	emit([]valueSample{createValue(6, reject), x}, 2, true)
	emit([]valueSample{createValue(7, keep, fail), createValue(8, reject, absent)}, 2, true)
	emit([]valueSample{createValue(6, keep), createValue(5, keep, fail)}, 2, true)

	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			samples := make([]valueSample, rng.IntN(10))
			for i := range samples {
				if i > 0 && rng.IntN(8) == 0 {
					samples[i] = samples[rng.IntN(i)]
					continue
				}
				visits := make([]valueVisit, 1+rng.IntN(5))
				for j := range visits {
					raw := make([]byte, rng.IntN(9))
					for k := range raw {
						raw[k] = byte(rng.Uint32())
					}
					action := rng.IntN(12)
					visits[j] = valueVisit{string(raw), 0, action == 0}
					if action == 1 {
						visits[j].reply = -1
					} else if action >= 7 {
						visits[j].reply = 1
					}
				}
				samples[i] = createValue(rng.IntN(10), visits...)
			}
			emit(samples, rng.IntN(len(samples)+1), rng.IntN(8) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
