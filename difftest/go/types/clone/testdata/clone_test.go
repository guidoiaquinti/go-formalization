package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func expectCloneNilPanic[T any](t *testing.T, rows *bufio.Writer, p *T) {
	t.Helper()
	defer func() {
		if raised := recover(); raised != nil {
			if _, ok := raised.(runtime.Error); ok {
				fmt.Fprintln(rows, "0|nil pointer panic")
				return
			}
			t.Fatalf("nil clone panic type = %T, want runtime.Error", raised)
		}
		t.Fatal("clone of a nil pointer returned normally")
	}()
	clone(p)
}

func verifyFlatClone[T any](t *testing.T, rows *bufio.Writer, p *T, hasSize bool, project func(*T) []int) *T {
	t.Helper()
	before := project(p)
	copy := clone(p)
	tag, label := 2, "zero-sized:"
	if hasSize {
		tag, label = 1, "separate:"
		if copy == p {
			t.Fatal("clone of a nonzero-sized value returned the original pointer")
		}
	}
	if copy == nil || !slices.Equal(project(copy), before) || !slices.Equal(project(p), before) {
		t.Fatal("clone did not reproduce the original top-level fields")
	}
	fmt.Fprint(rows, tag)
	fields := make([]string, len(before))
	for i, v := range before {
		fmt.Fprintf(rows, " %d", v)
		fields[i] = strconv.Itoa(v)
	}
	fmt.Fprintln(rows, "|"+label+strings.Join(fields, ","))
	return copy
}

func TestGoLeanTypesClone(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CLONE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)

	expectCloneNilPanic(t, rows, (*int)(nil))
	expectCloneNilPanic(t, rows, (*Signature)(nil))
	expectCloneNilPanic(t, rows, (*struct{})(nil))
	verifyFlatClone(t, rows, new(struct{}), false, func(*struct{}) []int { return nil })
	verifyFlatClone(t, rows, new([0]int), false, func(*[0]int) []int { return nil })
	scalar := func(value int) {
		copy := verifyFlatClone(t, rows, &value, true, func(p *int) []int { return []int{*p} })
		want := value
		*copy = ^want
		if value != want {
			t.Fatal("writing the clone changed the original integer")
		}
		value = 0
		if *copy != ^want {
			t.Fatal("writing the original changed the cloned integer")
		}
	}
	for _, value := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		scalar(value)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			scalar(int(random.Uint64()))
		}
	}

	fs := token.NewFileSet()
	source := `package fixture
func Plain() {}
func Generic[T any](value T, rest ...T) (T, bool) { return value, true }
type Record[T any] struct{}
func (Record[T]) Method(v T) T { return v }
var Bound = Record[int]{}.Method
var Unbound = Record[int].Method
var Instantiated = Generic[string]
`
	file, err := parser.ParseFile(fs, "methods.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	config := Config{}
	pkg, err := config.Check("probe/clone", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	lookup := func(name string) Type { return pkg.Scope().Lookup(name).Type() }
	method := lookup("Record").(*Named).Method(0)
	identities := make(map[any]int)
	id := func(value any) int {
		if prior, ok := identities[value]; ok {
			return prior
		}
		identities[value] = len(identities) + 1
		return identities[value]
	}
	project := func(p *Signature) []int {
		variadic := 0
		if p.variadic {
			variadic = 1
		}
		return []int{id(p.rparams), id(p.tparams), id(p.scope), id(p.recv), id(p.recvold),
			id(p.params), id(p.results), variadic}
	}
	for _, typ := range []Type{lookup("Plain"), lookup("Generic"), method.Type(),
		lookup("Bound"), lookup("Unbound"), lookup("Instantiated")} {
		input := typ.(*Signature)
		copy := verifyFlatClone(t, rows, input, true, project)
		original := *input
		copy.variadic = !copy.variadic
		copy.params = NewTuple(NewVar(token.NoPos, pkg, "replacement", Typ[Int]))
		if *input != original {
			t.Fatal("replacing fields in the copied signature changed its source")
		}
	}

	type fields struct {
		number int
		cell   *int
		items  []int
	}
	cell := 17
	for _, input := range []fields{
		{}, {number: 1, cell: &cell}, {number: 2, items: make([]int, 0, 2)},
		{number: 3, cell: &cell, items: []int{4, 5}}, {number: 4, items: make([]int, 0)},
	} {
		copy := verifyFlatClone(t, rows, &input, true, func(p *fields) []int {
			var backing *int
			if cap(p.items) != 0 {
				backing = &p.items[:cap(p.items)][0]
			}
			present := 0
			if p.items != nil {
				present = 1
			}
			return []int{p.number, id(p.cell), id(backing), len(p.items), cap(p.items), present}
		})
		if copy.cell != nil {
			*copy.cell = 19
			if *input.cell != 19 {
				t.Fatal("clone did not preserve the pointee shared by the copied field")
			}
		}
		if cap(copy.items) != 0 {
			copy.items[:cap(copy.items)][0] = 23
			if input.items[:cap(input.items)][0] != 23 {
				t.Fatal("clone did not preserve the slice backing array shared by the copied field")
			}
		}
		length, capacity, nilItems := len(input.items), cap(input.items), input.items == nil
		copy.items = nil
		if len(input.items) != length || cap(input.items) != capacity || (input.items == nil) != nilItems {
			t.Fatal("replacing a cloned slice field changed the original header")
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
