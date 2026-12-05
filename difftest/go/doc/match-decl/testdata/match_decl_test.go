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

type declNameSample struct {
	name  string
	reply int // 0 rejects, 1 accepts, 2 panics
	bad   bool
}

type declFieldSample struct {
	nilField bool
	names    []declNameSample
}

type declSpecSample struct {
	kind   int
	names  []declNameSample
	fields []declFieldSample
}

func declIdent(sample declNameSample) *ast.Ident {
	if sample.bad {
		return nil
	}
	return ast.NewIdent(sample.name)
}

func declFieldList(fields []declFieldSample) *ast.FieldList {
	out := &ast.FieldList{}
	for _, field := range fields {
		var typed *ast.Field
		if !field.nilField {
			typed = &ast.Field{Type: ast.NewIdent("Embedded")}
			for _, name := range field.names {
				typed.Names = append(typed.Names, declIdent(name))
			}
		}
		out.List = append(out.List, typed)
	}
	return out
}

func newDeclSpec(s declSpecSample) ast.Spec {
	switch s.kind {
	case 0:
		return &ast.ImportSpec{}
	case 1:
		return (*ast.ValueSpec)(nil)
	case 2:
		result := new(ast.ValueSpec)
		for _, name := range s.names {
			result.Names = append(result.Names, declIdent(name))
		}
		return result
	case 3:
		return (*ast.TypeSpec)(nil)
	}
	result := &ast.TypeSpec{
		Name:       declIdent(s.names[0]),
		TypeParams: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("ignored type parameter")}}}},
	}
	switch s.kind {
	case 4:
		result.Type = &ast.ParenExpr{X: ast.NewIdent("ignored type expression")}
	case 5:
		result.Type = (*ast.StructType)(nil)
	case 6:
		result.Type = (*ast.InterfaceType)(nil)
	case 7:
		result.Type = &ast.StructType{Fields: declFieldList(s.fields)}
	case 8:
		result.Type = &ast.InterfaceType{Methods: declFieldList(s.fields)}
	case 9:
		result.Type = &ast.StructType{}
	case 10:
		result.Type = &ast.InterfaceType{}
	}
	return result
}

// potentialDeclVisits is the fixture's independent order contract. It
// includes invalid dereferences but leaves short-circuiting to the oracle.
func potentialDeclVisits(specs []declSpecSample) []declNameSample {
	var visits []declNameSample
	for _, spec := range specs {
		switch spec.kind {
		case 0:
			continue
		case 1, 3:
			visits = append(visits, declNameSample{bad: true})
		case 2, 4, 9, 10:
			visits = append(visits, spec.names...)
		case 5, 6:
			visits = append(visits, spec.names[0], declNameSample{bad: true})
		case 7, 8:
			visits = append(visits, spec.names[0])
			for _, field := range spec.fields {
				if field.nilField {
					visits = append(visits, declNameSample{bad: true})
				} else {
					visits = append(visits, field.names...)
				}
			}
		}
	}
	return visits
}

func observeMatchDecl(declaration *ast.GenDecl, callback Filter) (result bool, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return matchDecl(declaration, callback), false
}

func TestGoLeanMatchDecl(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_MATCH_DECL_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(specs []declSpecSample, present, callbackPresent bool) {
		t.Helper()
		var declaration *ast.GenDecl
		if present {
			declaration = &ast.GenDecl{}
			for _, spec := range specs {
				declaration.Specs = append(declaration.Specs, newDeclSpec(spec))
			}
		}
		wantPanic := !present
		want := false
		var calls []declNameSample
		if present {
			for _, visit := range potentialDeclVisits(specs) {
				if visit.bad || !callbackPresent {
					wantPanic = true
					break
				}
				calls = append(calls, visit)
				if visit.reply != 0 {
					wantPanic = visit.reply == 2
					want = visit.reply == 1
					break
				}
			}
		}
		var callback Filter
		seen := 0
		if callbackPresent {
			callback = func(name string) bool {
				if seen >= len(calls) {
					t.Fatalf("unexpected callback with %q", name)
				}
				visit := calls[seen]
				if name != visit.name {
					t.Fatalf("callback %d: got %q, want %q", seen, name, visit.name)
				}
				seen++
				if visit.reply == 2 {
					panic("filter callback stopped")
				}
				return visit.reply == 1
			}
		}
		got, panicked := observeMatchDecl(declaration, callback)
		if panicked != wantPanic || (!panicked && got != want) || seen != len(calls) {
			t.Fatalf("matchDecl got %t, panic %t, %d calls; want %t, panic %t, %d calls for %+v",
				got, panicked, seen, want, wantPanic, len(calls), specs)
		}
		flag := func(x bool) int {
			if x {
				return 1
			}
			return 0
		}
		var input strings.Builder
		fmt.Fprintf(&input, "%d %d", flag(present), flag(callbackPresent))
		writeNames := func(names []declNameSample) {
			for _, name := range names {
				if name.bad {
					fmt.Fprint(&input, " -1")
					continue
				}
				fmt.Fprintf(&input, " %d %d", name.reply, len(name.name))
				for i := range len(name.name) {
					fmt.Fprintf(&input, " %d", name.name[i])
				}
			}
		}
		for _, spec := range specs {
			fmt.Fprintf(&input, " -5 %d", spec.kind)
			writeNames(spec.names)
			for _, field := range spec.fields {
				fmt.Fprint(&input, " -3")
				if field.nilField {
					fmt.Fprint(&input, " -2")
				} else {
					writeNames(field.names)
				}
			}
		}
		result := strconv.FormatBool(want)
		if wantPanic {
			result = "panic"
		}
		callWire := make([]string, len(calls))
		for i, visit := range calls {
			raw := make([]string, len(visit.name))
			for j := range len(visit.name) {
				raw[j] = strconv.Itoa(int(visit.name[j]))
			}
			callWire[i] = strconv.Itoa(len(raw)) + ":" + strings.Join(raw, ",")
		}
		fmt.Fprintf(out, "%s~%s@%s\n", input.String(), result, strings.Join(callWire, "|"))
	}
	no := declNameSample{name: "No"}
	yes := declNameSample{name: "Yes", reply: 1}
	stop := declNameSample{name: "\xff\x00", reply: 2}
	bad := declNameSample{bad: true}
	unnamed := declFieldSample{}
	methods := []declFieldSample{unnamed, {names: []declNameSample{no, yes}}, {nilField: true}}
	emit(nil, false, false)
	emit(nil, true, false)
	emit([]declSpecSample{{kind: 0}}, true, false)
	emit([]declSpecSample{{kind: 2}}, true, false)
	emit([]declSpecSample{{kind: 1}}, true, true)
	emit([]declSpecSample{{kind: 3}}, true, true)
	emit([]declSpecSample{{kind: 2, names: []declNameSample{no, yes, bad}}}, true, true)
	emit([]declSpecSample{{kind: 2, names: []declNameSample{no, stop, yes}}}, true, true)
	emit([]declSpecSample{{kind: 5, names: []declNameSample{yes}}}, true, true)
	emit([]declSpecSample{{kind: 6, names: []declNameSample{no}}}, true, true)
	emit([]declSpecSample{{kind: 7, names: []declNameSample{no}, fields: methods}}, true, true)
	emit([]declSpecSample{{kind: 8, names: []declNameSample{no}, fields: methods}}, true, true)
	emit([]declSpecSample{{kind: 8, names: []declNameSample{bad}, fields: methods}}, true, true)
	emit([]declSpecSample{{kind: 9, names: []declNameSample{no}}, {kind: 10, names: []declNameSample{no}}}, true, true)
	emit([]declSpecSample{{kind: 9, names: []declNameSample{yes}}}, true, false)
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		randomName := func() declNameSample {
			raw := make([]byte, random.IntN(10))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			choice := random.IntN(12)
			switch {
			case choice == 0:
				return declNameSample{bad: true}
			case choice == 1:
				return declNameSample{name: string(raw), reply: 2}
			case choice >= 8:
				return declNameSample{name: string(raw), reply: 1}
			default:
				return declNameSample{name: string(raw)}
			}
		}
		for range 20000 {
			specs := make([]declSpecSample, random.IntN(7))
			for i := range specs {
				spec := &specs[i]
				spec.kind = random.IntN(11)
				switch spec.kind {
				case 0, 1, 3:
				case 2:
					for range random.IntN(5) {
						spec.names = append(spec.names, randomName())
					}
				default:
					spec.names = []declNameSample{randomName()}
				}
				if spec.kind == 7 || spec.kind == 8 {
					for range random.IntN(5) {
						field := declFieldSample{nilField: random.IntN(9) == 0}
						if !field.nilField {
							for range random.IntN(4) {
								field.names = append(field.names, randomName())
							}
						}
						spec.fields = append(spec.fields, field)
					}
				}
			}
			emit(specs, random.IntN(10) != 0, random.IntN(8) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
