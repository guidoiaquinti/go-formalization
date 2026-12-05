package types

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerSubst(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_SUBST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	pkg := NewPackage("probe/checker-subst", "probe")
	named := NewNamed(NewTypeName(3, pkg, "N", nil), NewStruct(nil, nil), nil)
	i, s := Typ[Int], Typ[String]
	var typedBasic *Basic
	var checker *Checker
	paired := substMap{p: q, q: s}
	staticSlice := NewSlice(i)
	cases := []struct {
		kind         int
		typ          Type
		mapping      substMap
		expected     Type
		fresh, fault bool
	}{
		{0, nil, nil, nil, false, false},
		{0, nil, substMap{}, nil, false, false},
		{0, nil, substMap{p: nil}, nil, false, true},
		{0, nil, paired, nil, false, true},
		{1, i, nil, i, false, false},
		{1, i, paired, i, false, false},
		{1, typedBasic, paired, typedBasic, false, false},
		{2, p, nil, p, false, false},
		{2, p, substMap{p: nil}, p, false, false},
		{2, p, substMap{p: p}, p, false, false},
		{2, p, substMap{q: i}, p, false, false},
		{2, p, paired, q, false, false},
		{2, q, paired, s, false, false},
		{2, p, substMap{p: typedBasic}, typedBasic, false, false},
		{0, staticSlice, paired, staticSlice, false, false},
		{0, NewSlice(p), paired, NewSlice(q), true, false},
		{0, NewPointer(p), paired, NewPointer(q), true, false},
		{0, NewArray(p, 2), paired, NewArray(q, 2), true, false},
		{0, NewMap(p, q), paired, NewMap(q, s), true, false},
		{0, NewChan(RecvOnly, q), paired, NewChan(RecvOnly, s), true, false},
		{0, named, paired, named, false, false},
		{0, NewSlice(nil), paired, NewSlice(Typ[Invalid]), true, false},
	}
	ids := map[Type]int{}
	identity := func(typ Type) int {
		if typ == nil {
			return -1
		}
		if id, ok := ids[typ]; ok {
			return id
		}
		id := len(ids) + 1
		ids[typ] = id
		return id
	}
	for index, c := range cases {
		for flags := range 4 {
			var expanding *Named
			var ctxt *Context
			if flags&1 != 0 {
				expanding = named
			}
			if flags&2 != 0 {
				ctxt = NewContext()
			}
			var got Type
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = checker.subst(10, c.typ, c.mapping, expanding, ctxt)
			}()
			var output string
			switch {
			case flags == 0:
				message, ok := raised.(string)
				if !ok || !strings.HasSuffix(message, "/go/types/subst.go:59: assertion failed") {
					t.Fatalf("fixture %d: wanted assertion, got %T %v", index, raised, raised)
				}
				output = "assertion failed"
			case c.fault:
				if raised != "nil typ" {
					t.Fatalf("fixture %d: wanted nil-type panic, got %T %v", index, raised, raised)
				}
				output = "nil typ"
			case raised != nil:
				t.Fatalf("fixture %d: unexpected panic %v", index, raised)
			default:
				if c.fresh {
					if !Identical(got, c.expected) || got == c.typ || got == c.expected {
						t.Fatalf("fixture %d: wanted reconstructed type structurally identical to %v, got %v", index, c.expected, got)
					}
				} else if got != c.expected {
					t.Fatalf("fixture %d: wrong exact descriptor %T for %T", index, got, c.expected)
				}
				observed := identity(got)
				if c.fresh {
					observed = identity(c.expected)
				}
				output = strconv.Itoa(observed)
				if got == nil {
					output = "nil"
				}
			}
			delegated := identity(c.expected)
			if c.kind != 0 || len(c.mapping) == 0 {
				delegated = -1
			}
			fmt.Fprintf(rows, "%d %d %d %d %d", flags&1, (flags>>1)&1, c.kind, identity(c.typ), delegated)
			for _, parameter := range []*TypeParam{p, q} {
				if arg, ok := c.mapping[parameter]; ok {
					fmt.Fprintf(rows, " %d %d", identity(parameter), identity(arg))
				}
			}
			fmt.Fprintf(rows, "|%s\n", output)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
