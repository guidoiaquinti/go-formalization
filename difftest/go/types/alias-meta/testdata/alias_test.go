package types

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAliasMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ALIAS_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	arguments := []Type{Typ[Int], Typ[String], Typ[Bool]}
	identity := func(want bool, tag int) int {
		if want {
			return tag
		}
		return -1
	}
	for i := 0; ; i++ {
		var c struct {
			Object, Kind, Selected int
			Args                   []int
			Want                   string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned alias metadata rows", i)
				return
			}
			t.Fatal(err)
		}
		pkg := NewPackage("example.com/meta"+strconv.Itoa(c.Object), "meta")
		name := func(v string) *TypeName { return NewTypeName(token.NoPos, pkg, v, nil) }
		parameter := func(j int) *TypeParam {
			return NewTypeParam(name("T"+strconv.Itoa(j)), Universe.Lookup("any").Type())
		}
		var rhs Type = Typ[Int]
		if c.Kind == 2 || c.Kind == 3 {
			rhs = NewNamed(name("Named"), Typ[Int], nil)
		}
		if c.Kind == 3 {
			rhs = NewAlias(name("Nested"), NewAlias(name("Terminal"), rhs))
		}
		params := make([]*TypeParam, len(c.Args))
		for i := range params {
			params[i] = parameter(i)
		}
		underlying := Type(Typ[Int])
		rhsTag, underTag := c.Kind, 1
		if len(params) > 0 {
			rhs = NewSlice(params[c.Selected])
			underlying = rhs
			underTag = 4
		}
		obj := name("Alias")
		origin := NewAlias(obj, rhs)
		if c.Object%2 == 0 && len(params) == 0 {
			params = nil
		}
		origin.SetTypeParams(params)
		paramList := origin.TypeParams()
		if (paramList == nil) != (len(params) == 0) {
			t.Fatal("setter stored incorrect parameter-list nilness")
		}
		var indices []string
		for j, p := range params {
			if paramList.At(j) != p {
				t.Fatal("setter lost parameter identity")
			}
			indices = append(indices, strconv.Itoa(p.Index()))
		}
		if paramList.Len() != len(params) {
			t.Fatal("setter stored incorrect list length")
		}
		observe := func(a *Alias, expectedRHS, expectedUnderlying Type, rhsTag, underTag int) string {
			t.Helper()
			ps := a.TypeParams()
			if ps != paramList {
				t.Fatal("lost the origin parameter list identity")
			}
			sParams, sArgs := "-", "-"
			if ps != nil {
				values := make([]string, len(params))
				for j, p := range params {
					values[j] = strconv.Itoa(identity(ps.At(j) == p, j+1))
				}
				sParams = strings.Join(values, ",")
			}
			if args := a.TypeArgs(); args != nil {
				if args != a.targs || args.Len() != len(c.Args) {
					t.Fatal("lost type argument list identity or length")
				}
				values := make([]string, args.Len())
				for j := range values {
					values[j] = "-1"
					for jArg, candidate := range arguments {
						if args.At(j) == candidate {
							values[j] = strconv.Itoa(jArg + 1)
						}
					}
				}
				sArgs = strings.Join(values, ",")
			}
			return fmt.Sprintf("%d:%d:%d:%d:%s:%s",
				identity(a.Obj() == obj, c.Object), identity(a.Origin() == origin, c.Object),
				identity(a.Rhs() == expectedRHS, rhsTag), identity(a.Underlying() == expectedUnderlying, underTag),
				sParams, sArgs)
		}
		first := observe(origin, rhs, underlying, rhsTag, underTag)
		instance := "-"
		if len(c.Args) > 0 {
			args := make([]Type, len(c.Args))
			for i, id := range c.Args {
				args[i] = arguments[id-1]
			}
			actual, err := Instantiate(nil, origin, args, true)
			if err != nil {
				t.Fatal(err)
			}
			a := actual.(*Alias)
			if a == origin || a.obj == obj {
				t.Fatal("expected a distinct instantiated alias and object")
			}
			slice, ok := a.fromRHS.(*Slice)
			if !ok || slice == rhs || slice.Elem() != args[c.Selected] {
				t.Fatal("unexpected substituted alias RHS")
			}
			instance = observe(a, slice, slice, 5, 5) + ":" + strconv.Itoa(c.Args[c.Selected])
		}
		if got := first + "|" + strings.Join(indices, ",") + "|" + instance; got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
