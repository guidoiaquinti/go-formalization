package types

import (
	"bufio"
	"bytes"
	"fmt"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanTypesWriterTypes(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_WRITER_TYPES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	host, dep := NewPackage("probe/host", "host"), NewPackage("probe/dep", "dep")
	hn := NewNamed(NewTypeName(token.NoPos, host, "HNum", nil), Typ[Int], nil)
	dn := NewNamed(NewTypeName(token.NoPos, dep, "N", nil), Typ[Bool], nil)
	alias := NewAlias(NewTypeName(token.NoPos, dep, "Alias", nil), Typ[Int])
	comp := Universe.Lookup("comparable").Type()
	methodA := func() *Func {
		sig := NewSignatureType(nil, nil, nil,
			NewTuple(NewParam(token.NoPos, host, "x", Typ[Int])),
			NewTuple(NewParam(token.NoPos, host, "", Typ[Bool])), false)
		return NewFunc(token.NoPos, host, "A", sig)
	}
	methodZ := func() *Func { return NewFunc(token.NoPos, host, "Z", NewSignatureType(nil, nil, nil, nil, nil, false)) }
	union := func(terms ...*Term) *Union { return NewUnion(terms) }
	opts := []Qualifier{nil, func(p *Package) string { return p.Name() }, func(*Package) string { return "" },
		RelativeTo(host), func(p *Package) string {
			if p == host {
				return "H"
			}
			if p == dep {
				return "D"
			}
			return "U"
		}}
	prefixes := [][2]string{{"probe/host.", "probe/dep."}, {"host.", "dep."}, {"", ""}, {"", "probe/dep."}, {"H.", "D."}}
	for q, qual := range opts {
		h, n, a := prefixes[q][0]+"HNum", prefixes[q][1]+"N", prefixes[q][1]+"Alias"
		unsafePointer := "unsafe.Pointer"
		if q == 2 {
			unsafePointer = "Pointer"
		} else if q == 4 {
			unsafePointer = "U.Pointer"
		}
		wordUnion := union(NewTerm(true, Typ[Int]), NewTerm(false, dn))
		expectedUnion := "~int | " + n
		cases := []struct {
			typ  Type
			text string
		}{
			{nil, "<nil>"},
			{Typ[Int], "int"},
			{Typ[UnsafePointer], unsafePointer},
			{hn, h},
			{alias, a},
			{NewPointer(dn), "*" + n},
			{NewSlice(alias), "[]" + a},
			{NewArray(hn, 2), "[2]" + h},
			{NewChan(SendRecv, NewChan(RecvOnly, dn)), "chan (<-chan " + n + ")"},
			{NewMap(Typ[String], NewPointer(dn)), "map[string]*" + n},
			{NewStruct([]*Var{NewField(token.NoPos, host, "Field", alias, false)}, []string{"a"}), "struct{Field " + a + " \"a\"}"},
			{NewTuple(NewParam(token.NoPos, host, "x", hn), NewParam(token.NoPos, host, "", dn)), "(x " + h + ", " + n + ")"},
			{NewSignatureType(nil, nil, nil,
				NewTuple(NewParam(token.NoPos, host, "x", NewSlice(dn))),
				NewTuple(NewParam(token.NoPos, host, "", Typ[Bool])), true), "func(x ..." + n + ") bool"},
			{wordUnion, expectedUnion},
			{NewInterfaceType(nil, nil).Complete(), "interface{}"},
			{comp.Underlying(), "interface{comparable}"},
			{NewInterfaceType([]*Func{methodA()}, []Type{wordUnion}).Complete(), "interface{A(x int) bool; " + expectedUnion + "}"},
		}
		for initial, pre := range []string{"", "prior> "} {
			for i, c := range cases {
				var buf bytes.Buffer
				buf.WriteString(pre)
				w := newTypeWriter(&buf, qual)
				w.typ(c.typ)
				if len(w.seen) != 0 || buf.String() != pre+c.text {
					t.Fatalf("typ %d/%d: got %q want %q", q, i, buf.String(), pre+c.text)
				}
				fmt.Fprintf(rows, "0 %d %d %d|%s\n", q, initial, i, buf.String())
			}
		}
	}
	catalog := []*Term{NewTerm(true, Typ[Int]), NewTerm(false, dn),
		NewTerm(true, NewSlice(Typ[Uint8])), NewTerm(false, Typ[Float64]), NewTerm(false, Typ[String])}
	hashes := []string{"~int", "0probe/dep.N", "~[]uint8", "float64", "string"}
	group := func(mode, methodCount int, ids []int) {
		t.Helper()
		var methods []*Func
		var embeddeds []Type
		var methodText []string
		if methodCount >= 1 {
			methods = append(methods, methodA())
			methodText = append(methodText, "A(int)#bool")
		}
		if methodCount == 2 {
			methods = append(methods, methodZ())
			methodText = append(methodText, "Z()")
		}
		leading := strings.Join(methodText, ";")
		expected := leading
		switch mode {
		case 1:
			embeddeds = []Type{comp}
		case 2:
			embeddeds = []Type{Typ[Int], Typ[String]}
			expected += "∅"
		case 3:
			var terms []*Term
			var names []string
			for _, id := range ids {
				terms = append(terms, catalog[id])
				names = append(names, hashes[id])
			}
			embeddeds = []Type{union(terms...)}
			slices.Sort(names)
			if methodCount > 0 {
				expected += ";"
			}
			expected += strings.Join(names, "|")
		}
		iface := NewInterfaceType(methods, embeddeds).Complete()
		set := iface.typeSet()
		if mode == 1 && !set.comparable || mode == 2 && !set.terms.isEmpty() || mode == 3 && len(set.terms) != len(ids) {
			t.Fatalf("unexpected constructed type set mode %d: %s", mode, set)
		}
		for initial, pre := range []string{"", "prior> "} {
			var direct, wrapped bytes.Buffer
			direct.WriteString(pre)
			wrapped.WriteString(pre)
			ctx := NewContext()
			if ctx.getID(dn) != 0 {
				t.Fatal("unexpected context identity baseline")
			}
			newTypeHasher(&direct, ctx).typeSet(set)
			newTypeHasher(&wrapped, ctx).typ(iface)
			wantWrapped := pre + "interface{" + expected + "}"
			if direct.String() != pre+expected || wrapped.String() != wantWrapped {
				t.Fatalf("set mode=%d methods=%d terms=%v: got %q / %q want %q / %q", mode, methodCount, ids, direct.String(), wrapped.String(), pre+expected, wantWrapped)
			}
			fmt.Fprintf(rows, "1 %d %d %d", initial, methodCount, mode)
			for _, id := range ids {
				fmt.Fprintf(rows, " %d", id)
			}
			fmt.Fprintf(rows, "|%s|%s\n", direct.String(), wrapped.String())
		}
	}
	for m := range 3 {
		for mode := range 3 {
			group(mode, m, nil)
		}
		for a := range catalog {
			group(3, m, []int{a})
			for b := range catalog {
				if b != a {
					group(3, m, []int{a, b})
					for c := range catalog {
						if c != a && c != b {
							group(3, m, []int{a, b, c})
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
