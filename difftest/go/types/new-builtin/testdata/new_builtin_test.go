package types

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesNewBuiltin(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_NEW_BUILTIN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	expected := []string{
		"append", "cap", "clear", "close", "complex", "copy", "delete", "imag", "len", "make",
		"max", "min", "new", "panic", "print", "println", "real", "recover", "Add", "Alignof",
		"Offsetof", "Sizeof", "Slice", "SliceData", "String", "StringData", "assert", "trace",
	}
	if len(predeclaredFuncs) != len(expected) {
		t.Fatal("pinned builtin domain changed")
	}
	for index, name := range expected {
		first := newBuiltin(builtinId(index))
		second := newBuiltin(builtinId(index))
		want := Builtin{object: object{name: name, typ: Typ[Invalid]}, id: builtinId(index)}
		if first == nil || second == nil || first == second || *first != want || *second != want {
			t.Fatalf("id %d produced wrong object state or reused a descriptor", index)
		}
		fmt.Fprintf(rows, "%d|%d:%s:%t:%t:%d:%t:%d:%d:%t\n", index, first.id, first.name,
			first.typ == Typ[Invalid], first.parent == nil, first.pos, first.pkg == nil, first.order_, first.scopePos_, first != second)
	}
	for _, index := range []int{math.MinInt, math.MinInt + 1, -2, -1, len(expected), len(expected) + 1, math.MaxInt - 1, math.MaxInt} {
		func() {
			defer func() {
				if raised := recover(); raised != nil {
					if _, ok := raised.(runtime.Error); ok {
						fmt.Fprintf(rows, "%d|panic\n", index)
						return
					}
					t.Fatalf("id %d: unexpected panic %T %v", index, raised, raised)
				}
				t.Fatalf("id %d returned without a bounds panic", index)
			}()
			newBuiltin(builtinId(index))
		}()
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
