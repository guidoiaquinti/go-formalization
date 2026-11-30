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

func TestGoLeanNamedMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAMED_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	arguments := []Type{Typ[Int], Typ[String]}
	identity := func(ok bool, tag int) int {
		if ok {
			return tag
		}
		return -1
	}
	for i := 0; ; i++ {
		var c struct {
			Object, Kind, Methods, Selected int
			Args                            []int
			Want                            string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned named metadata fixtures", i)
				return
			}
			t.Fatal(err)
		}
		pkg := NewPackage("example.com/named"+strconv.Itoa(c.Object), "named")
		name := func(v string) *TypeName { return NewTypeName(token.NoPos, pkg, v, nil) }
		param := func(stem string, i int) *TypeParam {
			return NewTypeParam(name(stem+strconv.Itoa(i)), Universe.Lookup("any").Type())
		}
		obj := name("T")
		origin := NewNamed(obj, nil, nil)
		before := identity(origin.Underlying() == nil, 0)
		params := make([]*TypeParam, len(c.Args))
		for j := range params {
			params[j] = param("P", j)
		}
		if len(params) == 0 && c.Object == 1 {
			params = nil
		}
		origin.SetTypeParams(params)
		bound := origin.TypeParams()
		if (bound == nil) != (len(params) == 0) || bound.Len() != len(params) {
			t.Fatal("parameter list size or nilness changed")
		}
		indices := make([]string, len(params))
		for j, p := range params {
			if bound.At(j) != p {
				t.Fatal("changed bound parameter identity")
			}
			indices[j] = strconv.Itoa(p.Index())
		}
		var rhs Type
		switch c.Kind {
		case 1:
			rhs = Typ[Int]
		case 2:
			rhs = Typ[String]
		case 3:
			rhs = NewSlice(Typ[Bool])
		case 4:
			rhs = NewSlice(params[c.Selected])
		}
		origin.SetUnderlying(rhs)
		for j := range c.Methods {
			var recvType Type = origin
			var recvParams []*TypeParam
			if len(params) > 0 {
				recvParams = make([]*TypeParam, len(params))
				targs := make([]Type, len(params))
				for k := range recvParams {
					recvParams[k] = param("R"+strconv.Itoa(j)+"_", k)
					targs[k] = recvParams[k]
				}
				recvType, err = Instantiate(nil, origin, targs, true)
				if err != nil {
					t.Fatal(err)
				}
			}
			recv := NewVar(token.NoPos, pkg, "self", recvType)
			method := NewFunc(token.NoPos, pkg, "M"+strconv.Itoa(j), NewSignatureType(recv, recvParams, nil, nil, nil, false))
			origin.AddMethod(method)
		}
		observe := func(n *Named, expected Type, kind int) string {
			t.Helper()
			under := n.Underlying()
			if n.TypeParams() != bound {
				t.Fatal("lost origin parameter list")
			}
			p, a := "-", "-"
			if bound != nil {
				ids := make([]string, len(params))
				for j, value := range params {
					ids[j] = strconv.Itoa(identity(n.TypeParams().At(j) == value, j+1))
				}
				p = strings.Join(ids, ",")
			}
			if args := n.TypeArgs(); args != nil {
				if n.inst == nil || n.inst.targs != args || args.Len() != len(c.Args) {
					t.Fatal("changed argument list")
				}
				ids := make([]string, args.Len())
				for j, value := range c.Args {
					ids[j] = strconv.Itoa(identity(args.At(j) == arguments[value-1], value))
				}
				a = strings.Join(ids, ",")
			}
			return fmt.Sprintf("%d:%d:%d:%d:%s:%s:%d", identity(n.Obj() == obj, c.Object),
				identity(n.Origin() == origin, c.Object), identity(n.rhs() == expected, kind), identity(under == expected, kind), p, a, n.NumMethods())
		}
		first := observe(origin, rhs, c.Kind)
		instance := "-"
		if len(c.Args) > 0 {
			args := make([]Type, len(c.Args))
			for j, value := range c.Args {
				args[j] = arguments[value-1]
			}
			t0, err := Instantiate(nil, origin, args, true)
			if err != nil {
				t.Fatal(err)
			}
			n := t0.(*Named)
			if n == origin || n.obj == obj {
				t.Fatal("expected separate instance and synthetic object")
			}
			u, ok := n.Underlying().(*Slice)
			if !ok || u == rhs || u.Elem() != args[c.Selected] {
				t.Fatal("unexpected substituted underlying type")
			}
			instance = observe(n, u, 5) + ":" + strconv.Itoa(c.Args[c.Selected])
		}
		if got := fmt.Sprintf("%d|%s|%s|%s", before, first, strings.Join(indices, ","), instance); got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
