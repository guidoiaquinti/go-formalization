package types

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInterfaceProjection(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERFACE_PROJECTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	name := func(s string) *TypeName { return NewTypeName(1, nil, s, nil) }
	iface := NewInterfaceType(nil, nil).Complete()
	named := NewNamed(name("N"), iface, nil)
	alias := NewAlias(name("A"), iface)
	param := NewTypeParam(name("T"), iface)
	paramAlias := NewAlias(name("TA"), param)
	ptr := NewPointer(iface)
	incomplete := NewNamed(name("I"), nil, nil)
	pending := (*Checker)(nil).newNamed(name("Pending"), iface, nil)
	pendingAliasTarget := (*Checker)(nil).newNamed(name("PendingAliasTarget"), iface, nil)
	pendingAlias := NewAlias(name("PendingAlias"), pendingAliasTarget)
	pool := []Type{
		nil, Typ[Int], iface, named, alias, param, paramAlias, (*Interface)(nil), (*Pointer)(nil),
		ptr, NewPointer(named), NewPointer(param), NewPointer(paramAlias), NewPointer(Typ[Int]), NewPointer(nil),
		NewPointer((*Interface)(nil)), NewAlias(name("Chain"), alias), incomplete, NewAlias(name("AI"), incomplete),
		(*Named)(nil), (*TypeParam)(nil), NewNamed(name("PI"), ptr, nil), NewAlias(name("PA"), ptr),
		NewAlias(name("Missing"), nil), (*Alias)(nil), NewNamed(name("B"), Typ[Int], nil), pending, pendingAlias,
	}
	wants := []string{
		"0|false|panic|panic|panic|panic|panic",
		"0|false|false|false|0|false|1",
		"0|false|true|true|2|false|2",
		"3|false|true|true|2|false|2",
		"0|false|true|true|2|false|2",
		"0|true|true|false|0|false|2",
		"0|true|true|false|0|false|2",
		"0|false|true|true|0|false|7",
		"0|false|false|false|0|false|8",
		"0|false|false|false|0|true|9",
		"0|false|false|false|0|true|10",
		"0|false|false|false|0|true|11",
		"0|false|false|false|0|true|12",
		"0|false|false|false|0|false|13",
		"0|false|false|false|0|panic|14",
		"0|false|false|false|0|true|15",
		"0|false|true|true|2|false|2",
		"17|false|false|false|0|false|0",
		"17|false|false|false|0|false|0",
		"0|false|panic|panic|panic|panic|panic",
		"0|true|panic|false|0|panic|panic",
		"21|false|false|false|0|true|9",
		"0|false|false|false|0|true|9",
		"0|false|panic|panic|panic|panic|panic",
		"0|false|panic|panic|panic|panic|panic",
		"25|false|false|false|0|false|1",
		"26|false|true|true|2|false|0",
		"28|false|true|true|2|false|0",
	}
	ids := make(map[Type]int, len(pool))
	for i, typ := range pool {
		ids[typ] = i
	}
	ids[pendingAliasTarget] = 28
	id := func(typ Type) string {
		value, ok := ids[typ]
		if !ok {
			t.Fatalf("unexpected Type %T", typ)
		}
		return strconv.Itoa(value)
	}
	probe := func(f func() string) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return f()
	}
	count := len(pool)
	if override := os.Getenv("GOLEAN_INTERFACE_PROJECTION_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	for row := 0; ; row++ {
		var c struct {
			Type int
			Want string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned interface projection fixtures", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		x := pool[c.Type]
		var observed *Named
		if c.Type == 26 {
			observed = pending
		} else if c.Type == 27 {
			observed = pendingAliasTarget
		}
		safe := probe(func() string { return id(safeUnderlying(x)) })
		if observed != nil && (observed.underlying != nil || observed.stateHas(hasUnder)) {
			t.Fatal("safeUnderlying populated the pending Named cache")
		}
		n := asNamed(x)
		namedID := "0"
		if n != nil {
			namedID = id(n)
		}
		results := []string{
			namedID, strconv.FormatBool(isTypeParam(x)),
			probe(func() string { return strconv.FormatBool(IsInterface(x)) }),
			probe(func() string { return strconv.FormatBool(isNonTypeParamInterface(x)) }),
			probe(func() string {
				under := asInterface(x)
				if under == nil {
					return "0"
				}
				return id(under)
			}),
			probe(func() string { return strconv.FormatBool(isInterfacePtr(x)) }), safe,
		}
		if observed != nil && (observed.underlying != iface || !observed.stateHas(hasUnder)) {
			t.Fatal("ordinary Underlying did not resolve the pending Named")
		}
		got := strings.Join(results, "|")
		if got != wants[c.Type] || c.Want != wants[c.Type] {
			t.Fatalf("fixture %d: Go %q, Lean %q, want %q", c.Type, got, c.Want, wants[c.Type])
		}
	}
}
