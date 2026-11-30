package types

import (
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type fieldsFixture struct {
	Live, Parent, Pos, Pkg, Type, ScopePos, NextParent, NextType, NextPos int
	Order, NextOrder                                                      uint32
	Name                                                                  []byte
	Want                                                                  string
}

func TestGoLeanObjectFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPES_OBJECT_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	scopes := []*Scope{nil, NewScope(nil, 0, 0, "scope"), NewScope(nil, 0, 0, "scope")}
	pkgs := []*Package{nil, NewPackage("pkg", "pkg"), NewPackage("pkg", "pkg")}
	types := []Type{nil, (*Array)(nil), Typ[Int], NewSlice(Typ[Byte])}
	for row := 0; ; row++ {
		var r fieldsFixture
		if err := dec.Decode(&r); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned rows per declaration", row)
				return
			}
			t.Fatal(err)
		}
		raw := object{scopes[r.Parent], token.Pos(r.Pos), pkgs[r.Pkg], string(r.Name), types[r.Type], r.Order, token.Pos(r.ScopePos)}
		var o *object
		if r.Live != 0 {
			o = &raw
		}
		sid := func(v *Scope) string { return pointerWire(v, scopes) }
		pid := func(v *Package) string { return pointerWire(v, pkgs) }
		tid := func(v Type) string {
			for i, w := range types {
				if v == w {
					return []string{"nil", "typedNil", "2", "3"}[i]
				}
			}
			return "wrong"
		}
		serial := func(v *object) string {
			return fmt.Sprintf("%s/%d/%s/%s/%s/%d/%d", sid(v.parent), v.pos, pid(v.pkg), objectBytes(v.name), tid(v.typ), v.order_, v.scopePos_)
		}
		write := func(op func(*object)) string {
			var save *object
			if o != nil {
				duplicate := raw
				save = &duplicate
			}
			result := objectRead(func() string { op(save); return serial(save) })
			if result == "assertion" && save != nil && *save != raw {
				t.Fatal("failed order assertion changed receiver state")
			}
			return result
		}
		actual := []string{
			objectRead(func() string { return sid(o.Parent()) }),
			objectRead(func() string { return fmt.Sprint(o.Pos()) }),
			objectRead(func() string { return pid(o.Pkg()) }),
			objectRead(func() string { return objectBytes(o.Name()) }),
			objectRead(func() string { return tid(o.Type()) }),
			objectRead(o.String),
			objectRead(func() string { return fmt.Sprint(o.order()) }),
			objectRead(func() string { return fmt.Sprint(o.scopePos()) }),
			write(func(x *object) { x.setParent(scopes[r.NextParent]) }),
			write(func(x *object) { x.setType(types[r.NextType]) }),
			write(func(x *object) { x.setOrder(r.NextOrder) }),
			write(func(x *object) { x.setScopePos(token.Pos(r.NextPos)) }),
		}
		got := strings.Join(actual, "|")
		want := objectOracle(r)
		if got != r.Want || got != want {
			t.Fatalf("row %d: Go %q Lean %q oracle %q", row, got, r.Want, want)
		}
	}
}

func objectRead(call func() string) (out string) {
	defer func() {
		if p := recover(); p != nil {
			switch e := p.(type) {
			case runtime.Error:
				out = "nilpanic"
			case string:
				switch {
				case e == "abstract":
					out = "abstract"
				case strings.HasSuffix(e, ": assertion failed") || e == "assertion failed":
					out = "assertion"
				default:
					panic(p)
				}
			default:
				panic(p)
			}
		}
	}()
	return call()
}

func pointerWire[T comparable](v T, choices []T) string {
	for i, w := range choices {
		if v == w {
			return fieldID(i)
		}
	}
	return "wrong"
}

func fieldID(tag int) string {
	if tag == 0 {
		return "nil"
	}
	return strconv.Itoa(tag)
}

func objectBytes(s string) string {
	out := make([]string, len(s))
	for i, b := range []byte(s) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

func objectOracle(r fieldsFixture) string {
	before := [7]string{fieldID(r.Parent), strconv.Itoa(r.Pos), fieldID(r.Pkg), objectBytes(string(r.Name)),
		[]string{"nil", "typedNil", "2", "3"}[r.Type], fmt.Sprint(r.Order), strconv.Itoa(r.ScopePos)}
	raw := append(append([]string{}, before[:5]...), "abstract", before[5], before[6])
	replace := func(i int, v string) string {
		copy := before
		copy[i] = v
		return strings.Join(copy[:], "/")
	}
	updates := []string{replace(0, fieldID(r.NextParent)), replace(4, []string{"nil", "typedNil", "2", "3"}[r.NextType]),
		replace(5, fmt.Sprint(r.NextOrder)), replace(6, strconv.Itoa(r.NextPos))}
	if r.Live == 0 {
		for i := range raw {
			if i != 5 {
				raw[i] = "nilpanic"
			}
		}
		for i := range updates {
			updates[i] = "nilpanic"
		}
	}
	if r.NextOrder == 0 {
		updates[2] = "assertion"
	}
	return strings.Join(append(raw, updates...), "|")
}
