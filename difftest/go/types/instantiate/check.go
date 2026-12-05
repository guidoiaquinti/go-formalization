package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var values = []types.Type{types.Typ[types.Int], types.Typ[types.String]}

func origins() []types.Type {
	const source = `package fixture
	type Named[X ~int, Y ~string] struct { A X; B Y }
	func (n Named[X,Y]) Echo(x X) Y { panic("not called") }
	type Alias[X ~int, Y ~string] = struct { A X; B Y }
	func Func[X ~int, Y ~string]() (X,Y) { panic("not called") }
	type Ordinary int
	`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", source, 0)
	if err != nil {
		log.Fatal(err)
	}
	cfg := &types.Config{GoVersion: "go1.27"}
	pkg, err := cfg.Check("example.test/fixture", fset, []*ast.File{file}, nil)
	if err != nil {
		log.Fatal(err)
	}
	result := []types.Type{values[0]}
	for _, name := range []string{"Named", "Alias", "Func", "Ordinary"} {
		result = append(result, pkg.Scope().Lookup(name).Type())
	}
	return result
}

func observe(ctx *types.Context, origin types.Type, args []types.Type, validate bool) (inst types.Type, description string) {
	defer func() {
		if p := recover(); p != nil {
			message := fmt.Sprint(p)
			switch {
			case strings.Contains(message, "expected *Named, *Alias, or *Signature"):
				description = "bad origin"
			case strings.Contains(message, "empty type argument list"):
				description = "empty"
			case strings.Contains(message, "type arguments for type"):
				description = "count panic"
			default:
				log.Fatalf("unexpected panic for %s: %v", origin, p)
			}
		}
	}()
	inst, err := types.Instantiate(ctx, origin, args, validate)
	if err == nil {
		return inst, ""
	}
	var argument *types.ArgumentError
	switch {
	case errors.As(err, &argument):
		return inst, fmt.Sprintf("argument %d", argument.Index)
	case strings.Contains(err.Error(), "has no type parameters"):
		return inst, "not generic"
	case strings.Contains(err.Error(), "type arguments but have"):
		return inst, "wrong count"
	default:
		log.Fatalf("unexpected validation error for %s: %v", origin, err)
		return nil, ""
	}
}

func shape(kind int, instance, origin types.Type, args []types.Type) {
	var fields *types.Struct
	switch v := instance.(type) {
	case *types.Named:
		if kind != 1 || v.Origin() != origin || v.NumMethods() != 1 {
			log.Fatalf("named instance metadata disagrees: %v", v)
		}
		m := v.Method(0)
		original := origin.(*types.Named).Method(0)
		sig := m.Signature()
		if m == original || m.Pos() != original.Pos() || m.Scope() != nil ||
			sig.Params().At(0).Type() != args[0] || sig.Results().At(0).Type() != args[1] {
			log.Fatalf("method substitution disagrees: %v", m)
		}
		fields = v.Underlying().(*types.Struct)
	case *types.Alias:
		if kind != 2 || v.Origin() != origin {
			log.Fatalf("alias instance metadata disagrees: %v", v)
		}
		fields = v.Rhs().(*types.Struct)
	case *types.Signature:
		if kind != 3 || v.TypeParams().Len() != 0 || v.Results().Len() != 2 ||
			v.Results().At(0).Type() != args[0] || v.Results().At(1).Type() != args[1] {
			log.Fatalf("signature substitution disagrees: %v", v)
		}
		return
	default:
		log.Fatalf("unexpected instance %v of %T", instance, origin)
	}
	if fields.NumFields() != 2 || fields.Field(0).Type() != args[0] || fields.Field(1).Type() != args[1] {
		log.Fatalf("struct substitution disagrees: %v", fields)
	}
}

func expected(kind, arity int, args []int, validate bool) string {
	switch {
	case kind == 0:
		return "bad origin"
	case len(args) == 0:
		return "empty"
	case validate && arity == 0:
		return "not generic"
	case validate && len(args) != arity:
		return "wrong count"
	case validate && args[0] != 0:
		return "argument 0"
	case validate && args[1] != 1:
		return "argument 1"
	case len(args) != arity:
		return "count panic"
	default:
		return ""
	}
}

func main() {
	var input strings.Builder
	var rows, wants []string
	for i, origin := range origins() {
		kind, arity := i, 2
		if i == 0 || i == 4 {
			arity = 0
		}
		if i == 4 {
			kind = 1
		}
		for _, tags := range [][]int{nil, {0}, {0, 0}, {0, 1}, {1, 0}, {1, 1}, {0, 1, 0}} {
			args := make([]types.Type, len(tags))
			var parts []string
			for i, tag := range tags {
				args[i] = values[tag]
				parts = append(parts, fmt.Sprint(tag))
			}
			for validate := range 2 {
				if validate == 0 && kind == 1 && len(args) != 0 && len(args) != arity {
					// Wrong arity for named instances can fail during lazy expansion.
					continue
				}
				row := strings.TrimSpace(fmt.Sprintf("%d %d %d %s", kind, arity, validate, strings.Join(parts, " ")))
				want := expected(kind, arity, tags, validate == 1)
				ctx := types.NewContext()
				instance, got := observe(ctx, origin, args, validate == 1)
				if got != want || got != "" && instance != nil {
					log.Fatalf("case [%s]: got %q with instance %v, want %q", row, got, instance, want)
				}
				if got == "" {
					shape(kind, instance, origin, args)
					repeat, err := types.Instantiate(ctx, origin, args, validate == 1)
					if err != nil || repeat != instance {
						log.Fatalf("case [%s]: shared sequential context did not reuse instance", row)
					}
					fresh, err := types.Instantiate(nil, origin, args, validate == 1)
					if err != nil || fresh == instance || !types.Identical(fresh, instance) {
						log.Fatalf("case [%s]: fresh context did not produce identical fresh instance", row)
					}
					want = fmt.Sprintf("instance %d %s", kind, strings.Join(parts, ","))
				}
				fmt.Fprintln(&input, row)
				rows = append(rows, row)
				wants = append(wants, want)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-instantiate", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic Instantiate profiles agreed in Go and Lean\n", len(rows))
}
