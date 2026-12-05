package types

import (
	"bufio"
	"bytes"
	"fmt"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesWriterInternals(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_WRITER_INTERNALS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	host, dep := NewPackage("probe/host", "host"), NewPackage("probe/dep", "dep")
	n := NewNamed(NewTypeName(token.NoPos, host, "N", nil), Typ[Int], nil)
	a := NewAlias(NewTypeName(token.NoPos, dep, "Alias", nil), Typ[Int])
	slice := NewSlice(a)
	newBound := func() Type {
		return NewInterfaceType(nil, []Type{NewUnion([]*Term{NewTerm(true, Typ[Int])})}).Complete()
	}
	bounds := []Type{Universe.Lookup("any").Type(), Universe.Lookup("comparable").Type(), newBound(), newBound()}
	if bounds[2] == bounds[3] {
		t.Fatal("expected identical text with distinct bound identity")
	}
	qual := []Qualifier{nil, func(p *Package) string { return p.Name() }, func(*Package) string { return "" },
		RelativeTo(host), func(p *Package) string {
			if p == host {
				return "H"
			}
			return "D"
		}}
	prefixes := [][2]string{{"probe/host.", "probe/dep."}, {"host.", "dep."}, {"", ""}, {"", "probe/dep."}, {"H.", "D."}}
	type param struct {
		name string
		typ  Type
		text string
	}
	for mode, q := range qual {
		nt, at := prefixes[mode][0]+"N", prefixes[mode][1]+"Alias"
		st := "[]" + at
		for initial, pre := range []string{"", "prior> "} {
			for show := range 2 {
				for layout := range 4 {
					var params, results []param
					var lt []Type
					var listText []string
					variadic := false
					switch layout {
					case 1:
						params = []param{{"x", n, nt}}
						results = []param{{"", a, at}}
						lt = []Type{Typ[Int], n, a}
						listText = []string{"int", nt, at}
					case 2:
						params = []param{{"", Typ[Int], "int"}, {"opts", slice, "..." + at}}
						results = []param{{"result", slice, st}}
						lt = []Type{a, slice}
						listText = []string{at, st}
						variadic = true
					case 3:
						params = []param{{"x", Typ[Int], "int"}, {"y", slice, st}}
						results = []param{{"", n, nt}, {"ok", Typ[Bool], "bool"}}
						lt = []Type{slice, n, Typ[Int]}
						listText = []string{st, nt, "int"}
					}
					makeTuple := func(ps []param) (*Tuple, string) {
						vars := make([]*Var, len(ps))
						text := make([]string, len(ps))
						for i, p := range ps {
							vars[i] = NewParam(token.NoPos, host, p.name, p.typ)
							text[i] = p.text
							if show == 1 && p.name != "" {
								text[i] = p.name + " " + text[i]
							}
						}
						return NewTuple(vars...), "(" + strings.Join(text, ", ") + ")"
					}
					p, pt := makeTuple(params)
					r, rt := makeTuple(results)
					for _, constraints := range constraintProfiles() {
						tps := make([]*TypeParam, len(constraints))
						boundTexts := []string{"any", "comparable", "interface{~int}", "interface{~int}"}
						var groups []string
						for i, id := range constraints {
							name := string(rune('T' + i))
							tps[i] = NewTypeParam(NewTypeName(token.NoPos, host, name, nil), bounds[id])
							groups = append(groups, name)
							if i+1 == len(constraints) || constraints[i+1] != id {
								groups[i] += " " + boundTexts[id]
							}
						}
						tpText := "[" + strings.Join(groups, ", ") + "]"
						signature := pt
						if len(tps) > 0 {
							signature = tpText + signature
						}
						if len(results) == 1 && results[0].name == "" {
							signature += " " + results[0].text
						} else if len(results) > 0 {
							signature += " " + rt
						}
						sig := NewSignatureType(nil, nil, tps, p, r, variadic)
						for typeMode, obj := range []*TypeName{Universe.Lookup("int").(*TypeName), n.Obj(), a.Obj()} {
							writers := []func(*typeWriter){
								func(w *typeWriter) { w.signature(sig) },
								func(w *typeWriter) { w.tuple(p, variadic) },
								func(w *typeWriter) { w.typeName(obj) },
								func(w *typeWriter) { w.typeList(lt) },
								func(w *typeWriter) { w.tParamList(tps) },
							}
							expected := []string{signature, pt, []string{"int", nt, at}[typeMode], "[" + strings.Join(listText, ", ") + "]", tpText}
							var got []string
							for i, write := range writers {
								var buf bytes.Buffer
								buf.WriteString(pre)
								w := newTypeWriter(&buf, q)
								w.paramNames = show == 1
								write(w)
								if buf.String() != pre+expected[i] {
									t.Fatalf("writer %d mode %d layout %d bounds %v: got %q want %q", i, mode, layout, constraints, buf.String(), pre+expected[i])
								}
								got = append(got, buf.String())
							}
							fmt.Fprintf(rows, "%d %d %d %d %d", mode, initial, show, layout, typeMode)
							for _, id := range constraints {
								fmt.Fprintf(rows, " %d", id)
							}
							fmt.Fprintf(rows, "|%s\n", strings.Join(got, "|"))
						}
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

func constraintProfiles() [][]int {
	result := [][]int{nil}
	for a := range 4 {
		result = append(result, []int{a})
		for b := range 4 {
			result = append(result, []int{a, b})
			for c := range 4 {
				result = append(result, []int{a, b, c})
			}
		}
	}
	return result
}
