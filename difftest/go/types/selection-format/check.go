package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureImporter struct{ pkg *types.Package }

func (i fixtureImporter) Import(path string) (*types.Package, error) {
	if path != i.pkg.Path() {
		return nil, fmt.Errorf("unexpected import %q", path)
	}
	return i.pkg, nil
}

type selectionCase struct {
	variable               string
	kind                   types.SelectionKind
	receiver, name, suffix string
}

func parse(fset *token.FileSet, name, source string) *ast.File {
	file, err := parser.ParseFile(fset, name, source, 0)
	if err != nil {
		log.Fatal(err)
	}
	return file
}

func main() {
	var input strings.Builder
	var wants []string
	writeText := func(text string) {
		for _, c := range text {
			fmt.Fprintf(&input, " %d", c)
		}
	}
	builtinCount := 0
	for _, scope := range []*types.Scope{types.Universe, types.Unsafe.Scope()} {
		qualifier := ""
		inUnsafe := 0
		if scope == types.Unsafe.Scope() {
			qualifier = "unsafe."
			inUnsafe = 1
		}
		for _, name := range scope.Names() {
			obj, ok := scope.Lookup(name).(*types.Builtin)
			if !ok {
				continue
			}
			want := "builtin " + qualifier + name
			if got := obj.String(); got != want {
				log.Fatalf("builtin %s: Go %q want %q", name, got, want)
			}
			fmt.Fprintf(&input, "0 %d", inUnsafe)
			writeText(name)
			fmt.Fprintln(&input)
			wants = append(wants, want)
			builtinCount++
		}
	}
	fset := token.NewFileSet()
	dependency := parse(fset, "dep.go", `package dep
type Num int
type Foreign struct { Value Num }
func (f Foreign) Echo(n Num) Num { return n }
`)
	dep, err := new(types.Config).Check("probe/dep", fset, []*ast.File{dependency}, nil)
	if err != nil {
		log.Fatal(err)
	}
	file := parse(fset, "host.go", `package host
import ext "probe/dep"
type Local struct { Value ext.Num; F func(ext.Num) bool }
func (r Local) Meth(x ext.Num, opts ...string) (value ext.Num, ok bool) { return x,true }
func (*Local) Ptr() {}
func (Local) Plain() {}
type Outer struct { *Local }
type Face interface { Query(ext.Num) bool }
type Box[T any] struct { Item T }
var L Local
var P *Local
var O Outer
var I Face
var A struct { Value ext.Num }
var B Box[ext.Num]
var E ext.Foreign
var F1 = L.Value
var F2 = P.Value
var F3 = O.Value
var F4 = A.Value
var F5 = B.Item
var F6 = E.Value
var F7 = L.F
var M1 = L.Meth
var M2 = P.Meth
var M3 = O.Meth
var M4 = I.Query
var M5 = E.Echo
var M6 = L.Ptr
var X1 = Local.Meth
var X2 = (*Local).Meth
var X3 = Outer.Meth
var X4 = (*Local).Ptr
var X5 = Local.Plain
var X6 = ext.Foreign.Echo
`)
	info := types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	config := types.Config{Importer: fixtureImporter{dep}}
	pkg, err := config.Check("probe/host", fset, []*ast.File{file}, &info)
	if err != nil {
		log.Fatal(err)
	}
	selections := make(map[string]*types.Selection)
	for _, decl := range file.Decls {
		vars, ok := decl.(*ast.GenDecl)
		if !ok || vars.Tok != token.VAR {
			continue
		}
		for _, spec := range vars.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Values) != 1 {
				continue
			}
			selector, ok := v.Values[0].(*ast.SelectorExpr)
			if ok {
				selections[v.Names[0].Name] = info.Selections[selector]
			}
		}
	}
	method := "(x %Num, opts ...string) (value %Num, ok bool)"
	cases := []selectionCase{
		{"F1", types.FieldVal, "@Local", "Value", "%Num"},
		{"F2", types.FieldVal, "*@Local", "Value", "%Num"},
		{"F3", types.FieldVal, "@Outer", "Value", "%Num"},
		{"F4", types.FieldVal, "struct{Value %Num}", "Value", "%Num"},
		{"F5", types.FieldVal, "@Box[%Num]", "Item", "%Num"},
		{"F6", types.FieldVal, "%Foreign", "Value", "%Num"},
		{"F7", types.FieldVal, "@Local", "F", "func(%Num) bool"},
		{"M1", types.MethodVal, "@Local", "Meth", method},
		{"M2", types.MethodVal, "*@Local", "Meth", method},
		{"M3", types.MethodVal, "@Outer", "Meth", method},
		{"M4", types.MethodVal, "@Face", "Query", "(%Num) bool"},
		{"M5", types.MethodVal, "%Foreign", "Echo", "(n %Num) %Num"},
		{"M6", types.MethodVal, "@Local", "Ptr", "()"},
		{"X1", types.MethodExpr, "@Local", "Meth", "(r @Local, " + method[1:]},
		{"X2", types.MethodExpr, "*@Local", "Meth", "(r *@Local, " + method[1:]},
		{"X3", types.MethodExpr, "@Outer", "Meth", "(r @Outer, " + method[1:]},
		{"X4", types.MethodExpr, "*@Local", "Ptr", "(*@Local)"},
		{"X5", types.MethodExpr, "@Local", "Plain", "(@Local)"},
		{"X6", types.MethodExpr, "%Foreign", "Echo", "(f %Foreign, n %Num) %Num"},
	}
	if len(selections) != len(cases) {
		log.Fatalf("unexpected selection catalog size %d", len(selections))
	}
	qualifiers := []types.Qualifier{nil, func(p *types.Package) string { return p.Name() }, func(*types.Package) string { return "" },
		func(p *types.Package) string {
			if p == pkg {
				return "H"
			}
			if p == dep {
				return "D"
			}
			log.Fatalf("unexpected package %v", p)
			return ""
		},
		types.RelativeTo(pkg)}
	prefixes := [][2]string{{"probe/host.", "probe/dep."}, {"host.", "dep."}, {"", ""}, {"H.", "D."}, {"", "probe/dep."}}
	labels := []string{"field", "method", "method expr"}
	expected := func(c selectionCase, mode int) string {
		replace := strings.NewReplacer("@", prefixes[mode][0], "%", prefixes[mode][1])
		join := ""
		if c.kind == types.FieldVal {
			join = " "
		}
		return labels[c.kind] + " (" + replace.Replace(c.receiver) + ") " + c.name + join + replace.Replace(c.suffix)
	}
	for _, c := range cases {
		selection := selections[c.variable]
		if selection == nil || selection.Kind() != c.kind {
			log.Fatalf("selection %s missing or unexpected kind", c.variable)
		}
		defaultText := expected(c, 0)
		if got := selection.String(); got != defaultText {
			log.Fatalf("%s.String: Go %q want %q", c.variable, got, defaultText)
		}
		for mode, q := range qualifiers {
			want := expected(c, mode)
			if got := types.SelectionString(selection, q); got != want {
				log.Fatalf("SelectionString %s mode %d: Go %q want %q", c.variable, mode, got, want)
			}
			fmt.Fprintf(&input, "1 %d %d %d %d", c.kind, mode, len(c.receiver), len(c.name))
			writeText(c.receiver + c.name + c.suffix)
			fmt.Fprintln(&input)
			wants = append(wants, want+"|"+defaultText)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-selection-format", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d builtins, %d selections, %d qualifier profiles agreed in Go and Lean\n", builtinCount, len(cases), len(cases)*len(qualifiers))
}
