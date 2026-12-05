package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strconv"
	"strings"
	"testing"
)

type checkerAccessImporter struct{ pkg *Package }

func (i checkerAccessImporter) Import(path string) (*Package, error) {
	if path != i.pkg.Path() {
		return nil, fmt.Errorf("unexpected import %q", path)
	}
	return i.pkg, nil
}

func TestGoLeanTypesCheckerAccess(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_ACCESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	parseFile := func(name, src string) *ast.File {
		t.Helper()
		file, err := parser.ParseFile(fs, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	imported, err := new(Config).Check("probe/dep", fs, []*ast.File{parseFile("dep.go", "package dep; const C = 17; const K = -9")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	file := parseFile("decls.go", `package access
 import q "probe/dep"
 type T struct { F int }
 func (T) M() bool { return false }
 func (*T) N() string { return "" }
 func (T) W(bool) int { return 0 }
 type E struct { T }
 type EP struct { *T }
 type D2 struct { Pad int; *E }
 type U struct { F bool }
 type Amb struct { T; U }
 type Shadow struct { T; F bool }
 type Shallower struct { E; U }
 type Multiple struct { E; Shadow }
 var X T
 var P *T
 var D E
 var PD EP
 var Deep D2
 var B Amb
 var H Shadow
 var L Shallower
 var Z Multiple
 var A [3]int
 var R *[3]int
 var A0 [0]bool
 var R5 *[5]bool
 func Result() [5]bool { return [5]bool{} }
 var S []bool
 var M map[string]int
 var MI map[int]bool
 var MB map[bool]string
 var MU map[byte]string
 var ST string
 var J uint8
 var I int
 var _ = q.C
 `)
	pkg := NewPackage("probe/access", "access")
	info := &Info{Uses: map[*ast.Ident]Object{}, Scopes: map[ast.Node]*Scope{}, Selections: map[*ast.SelectorExpr]*Selection{}}
	var diagnostics []Error
	check := NewChecker(&Config{Importer: checkerAccessImporter{imported}, Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = info.Scopes[file]
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	check.version = go1_27
	parse := func(s string, offset int) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "access.go", strings.Repeat(" ", offset)+s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	position := func(e ast.Expr) int { return fs.Position(e.Pos()).Offset }
	diagnostic := func(src string) (string, int) {
		t.Helper()
		label, at := "", 0
		if len(diagnostics) > 1 {
			t.Fatalf("%s: extra diagnostics %v", src, diagnostics)
		}
		if len(diagnostics) == 1 {
			e := diagnostics[0]
			at = fs.Position(e.Pos).Offset
			label = map[Code]string{InvalidMethodExpr: "pointer", AmbiguousSelector: "ambiguous", UndeclaredImportedName: "import",
				IncompatibleAssign: "key", TruncatedFloat: "fraction", InvalidConstVal: "conversion", NonIndexableOperand: "nonindexable",
				NumericOverflow: "overflow"}[e.go116code]
			switch e.go116code {
			case MissingFieldOrMethod:
				label = "missing"
				if strings.Contains(e.Msg, "must be value") {
					label = "field-on-type"
				}
			case InvalidIndex:
				if strings.Contains(e.Msg, "must not be negative") {
					label = "negative"
				}
				if strings.Contains(e.Msg, "out of bounds") {
					label = "bounds"
				}
			}
			if label == "" {
				t.Fatalf("%s: unknown diagnostic %v", src, e)
			}
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil
		return label, at
	}
	names := map[string]int{}
	for i, name := range []string{"F", "M", "N", "T", "U", "E", "D2", "Pad", "W", "Missing", "C", "K", "Shadow", "Result"} {
		names[name] = i + 1
	}
	namedTypes := []string{"T", "E", "EP", "D2", "U", "Amb", "Shadow", "Shallower", "Multiple"}
	tids := map[Type]int{Typ[Int]: 1, Typ[Bool]: 2, Typ[String]: 3, Typ[UntypedInt]: 5}
	for i, name := range namedTypes {
		tids[pkg.Scope().Lookup(name).Type()] = 10 + i
	}
	var typeID func(Type) int
	typeID = func(typ Type) int {
		t.Helper()
		if id := tids[typ]; id != 0 {
			return id
		}
		if Identical(typ, Typ[Uint8]) {
			return 4
		}
		if p, ok := typ.(*Pointer); ok {
			return 100 + typeID(p.Elem())
		}
		t.Fatalf("unregistered type %v", typ)
		return 0
	}
	sequence := func(xs []int) string {
		words := make([]string, len(xs))
		for i, x := range xs {
			words[i] = strconv.Itoa(x)
		}
		return strings.Join(words, ",")
	}
	objects := map[Object]int{}
	id := func(obj Object) int {
		if n := objects[obj]; n != 0 {
			return n
		}
		n := len(objects) + 1
		objects[obj] = n
		return n
	}
	var structWire strings.Builder
	for _, name := range namedTypes {
		named := pkg.Scope().Lookup(name).Type().(*Named)
		shape := named.Underlying().(*Struct)
		fmt.Fprintf(&structWire, " %d %d", typeID(named), shape.NumFields()+named.NumMethods())
		for i := 0; i < shape.NumFields(); i++ {
			f := shape.Field(i)
			embed, ptr := 0, false
			if f.Embedded() {
				embedded := f.Type()
				if p, ok := embedded.(*Pointer); ok {
					embedded, ptr = p.Elem(), true
				}
				embed = typeID(embedded)
			}
			fmt.Fprintf(&structWire, " 0 %d %d %d %d %d %d", names[f.Name()], id(f), i, typeID(f.Type()), embed, flag(ptr))
		}
		for i := 0; i < named.NumMethods(); i++ {
			method := named.Method(i)
			sig := method.Type().(*Signature)
			_, ptr := sig.Recv().Type().(*Pointer)
			arg := 0
			if sig.Params().Len() == 1 {
				arg = typeID(sig.Params().At(0).Type())
			}
			fmt.Fprintf(&structWire, " 1 %d %d %d %d %d %d", names[method.Name()], id(method), i, flag(ptr), typeID(sig.Results().At(0).Type()), arg)
		}
	}
	var importWire strings.Builder
	for _, name := range imported.Scope().Names() {
		c := imported.Scope().Lookup(name).(*Const)
		fmt.Fprintf(&importWire, " %d %d %d %s", names[name], id(c), typeID(c.Type()), c.Val().ExactString())
	}
	selector := func(src string, offset int) (*ast.SelectorExpr, string) {
		t.Helper()
		e := parse(src, offset).(*ast.SelectorExpr)
		var x operand
		check.selector(&x, e, false)
		report, at := diagnostic(src)
		sel := info.Selections[e]
		obj := info.Uses[e.Sel]
		if report != "" {
			if x.isValid() || sel != nil || obj != nil {
				t.Fatalf("%s: invalid selector retained an operand or Info", src)
			}
			return e, fmt.Sprintf("%s@%d", report, at)
		}
		if obj == nil || objects[obj] == 0 {
			t.Fatalf("%s: unknown use %v", src, obj)
		}
		if sel == nil {
			if x.mode() != constant_ || x.val == nil {
				t.Fatalf("%s: unexpected qualified operand %v", src, x)
			}
			return e, fmt.Sprintf("constant:%d:%d:%s", objects[obj], typeID(x.typ()), x.val.ExactString())
		}
		if sel.Obj() != obj {
			t.Fatalf("%s: selection and use disagree", src)
		}
		if sel.Kind() == FieldVal {
			if x.mode() != variable && x.mode() != value {
				t.Fatalf("%s: unexpected field mode %v", src, x)
			}
			return e, fmt.Sprintf("field:%d:%d:%s:%t:%t", objects[obj], typeID(x.typ()), sequence(sel.Index()), sel.Indirect(), x.mode() == variable)
		}
		sig, ok := x.typ().(*Signature)
		if x.mode() != value || !ok || sig.Results().Len() != 1 {
			t.Fatalf("%s: unexpected method operand %v", src, x)
		}
		params := make([]int, sig.Params().Len())
		for i := range params {
			params[i] = typeID(sig.Params().At(i).Type())
		}
		return e, fmt.Sprintf("method:%d:%s:%t:%t:%s:%d", objects[obj], sequence(sel.Index()), sel.Indirect(), sel.Kind() == MethodExpr, sequence(params), typeID(sig.Results().At(0).Type()))
	}
	for offset := 0; offset <= 4; offset++ {
		for _, recv := range []string{"X", "P", "D", "PD", "Deep", "B", "H", "L", "Z", "T", "(*T)", "(T{})", "D2"} {
			for _, name := range []string{"F", "M", "N", "T", "Pad", "W", "Missing"} {
				e, got := selector(recv+"."+name, offset)
				var receiver operand
				check.exprOrType(&receiver, e.X, true)
				if report, _ := diagnostic(recv); report != "" || !receiver.isValid() {
					t.Fatalf("%s: cannot determine receiver", recv)
				}
				typ := receiver.typ()
				p, pointer := typ.(*Pointer)
				if pointer {
					typ = p.Elem()
				}
				fmt.Fprintf(rows, "0 %d %d %d %d %d %d %d%s|%s\n", flag(receiver.mode() == typexpr),
					typeID(typ), flag(pointer), flag(receiver.mode() == variable),
					names[name], position(e.X), position(e.Sel), structWire.String(), got)
			}
		}
		for _, name := range []string{"C", "K", "Missing"} {
			e, got := selector("q."+name, offset)
			fmt.Fprintf(rows, "1 %d %d %d%s|%s\n", names[name], position(e.X), position(e.Sel), importWire.String(), got)
		}
	}
	keys := []struct {
		text      string
		kind, val int
	}{
		{"I", 1, 1}, {"J", 1, 4}, {"0.5", 2, 0}, {"true", 4, 0}, {"\"key\"", 3, 0},
	}
	for n := -2; n <= 6; n++ {
		keys = append(keys, struct {
			text      string
			kind, val int
		}{fmt.Sprint(n), 0, n})
	}
	keys = append(keys, struct {
		text      string
		kind, val int
	}{"256", 0, 256})
	for _, base := range []string{"A", "A0", "R", "R5", "Result()", "S", "\"abc\"", "\"a\"", "ST", "M", "MI", "MB", "MU", "I"} {
		for _, key := range keys {
			src := base + "[" + key.text + "]"
			e := parse(src, 2).(*ast.IndexExpr)
			var source operand
			check.expr(nil, &source, e.X)
			if report, _ := diagnostic(base); report != "" || !source.isValid() {
				t.Fatalf("%s: cannot determine indexed base", base)
			}
			kind, elem, size := 5, 0, int64(0)
			switch typ := source.typ().Underlying().(type) {
			case *Array:
				kind, elem, size = 0, typeID(typ.Elem()), typ.Len()
			case *Pointer:
				arr := typ.Elem().Underlying().(*Array)
				kind, elem, size = 1, typeID(arr.Elem()), arr.Len()
			case *Slice:
				kind, elem = 2, typeID(typ.Elem())
			case *Map:
				kind, elem, size = 4, typeID(typ.Elem()), int64(typeID(typ.Key()))
			case *Basic:
				if isString(typ) {
					kind, elem, size = 3, 4, -1
					if source.mode() == constant_ {
						size = int64(constant.StringLen(source.val))
					}
				}
			}
			var x operand
			if check.indexExpr(&x, unpackIndexedExpr(e)) {
				t.Fatalf("%s treated as generic instantiation", src)
			}
			got := "invalid"
			if x.isValid() {
				mode := map[operandMode]string{variable: "var", value: "value", mapindex: "map"}[x.mode()]
				if mode == "" {
					t.Fatalf("%s: unexpected operand mode %v", src, x)
				}
				if kind == 3 && x.typ() != Universe.Lookup("byte").Type() {
					t.Fatalf("%s lost byte descriptor", src)
				}
				got = fmt.Sprintf("%s:%d", mode, typeID(x.typ()))
			}
			if name, at := diagnostic(src); name != "" {
				got += fmt.Sprintf(":%s@%d", name, at)
			}
			fmt.Fprintf(rows, "2 %d %d %d %d %d %d %d %d|%s\n",
				kind, elem, size, flag(source.mode() == variable), key.kind, key.val, position(e.X), position(e.Index), got)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
