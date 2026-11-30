package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNamedMethodInstances(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAMED_INSTANCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	fset := token.NewFileSet()
	source, err := parser.ParseFile(fset, "box.go", `package p
type Box[T any] struct{}
func (b Box[T]) First(x T) T { return x }
func (b *Box[T]) Second(x []T) []T { return x }
func (b Box[T]) Fixed(x bool) bool { return x }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(Config).Check("p", fset, []*ast.File{source}, nil)
	if err != nil {
		t.Fatal(err)
	}
	origin := pkg.Scope().Lookup("Box").Type().(*Named)
	args := []Type{Typ[Int], Typ[String], Typ[Uint8]}
	for rowID := 0; ; rowID++ {
		var row struct {
			Arg  int
			Ops  [3]int
			Want string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if rowID == 0 {
				t.Fatal("no instantiated methods fixtures")
			}
			t.Logf("pinned instantiated method transitions matched %d rows", rowID)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		arg := args[row.Arg-1]
		value, err := Instantiate(nil, origin, []Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		box := value.(*Named)
		if box.inst.expandedMethods != 0 || box.NumMethods() != 3 || len(box.methods) != 0 {
			t.Fatal("fixture begins with expanded methods")
		}
		var cache [3]*Func
		var steps []string
		for _, op := range row.Ops {
			var observed []string
			inspect := func(i int, method *Func) {
				t.Helper()
				original := origin.Method(i)
				if original.Signature().RecvTypeParams().Len() != 1 {
					t.Fatalf("row %d method %d modified the origin's receiver parameters", rowID, i)
				}
				if method == nil || method == original || method.Name() != original.Name() || method.Signature() == original.Signature() {
					t.Fatalf("row %d method %d did not have a distinct expanded signature", rowID, i)
				}
				if cache[i] != nil && cache[i] != method {
					t.Fatalf("row %d method %d did not reuse its cached pointer", rowID, i)
				}
				cache[i] = method
				sig := method.Signature()
				receiver := sig.Recv().Type()
				recvBase := receiver
				ptr, hasPointer := receiver.(*Pointer)
				if hasPointer {
					recvBase = ptr.Elem()
				}
				if recvBase != box || hasPointer != (i == 1) || sig.RecvTypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
					t.Fatalf("row %d method %d unexpected receiver or signature: %v", rowID, i, sig)
				}
				paramType := []Type{arg, NewSlice(arg), Typ[Bool]}[i]
				if !Identical(sig.Params().At(0).Type(), paramType) || !Identical(sig.Results().At(0).Type(), paramType) {
					t.Fatalf("row %d method %d failed type substitution: %v", rowID, i, sig)
				}
				code := []int{row.Arg, row.Arg + 16, 4}[i]
				observed = append(observed, fmt.Sprintf("%d:%d:%t", 11+i, code, hasPointer))
			}
			if op >= 0 {
				inspect(op, box.Method(op))
			} else {
				for method := range box.Methods() {
					inspect(len(observed), method)
					if len(observed) >= -op {
						break
					}
				}
			}
			if len(box.methods) != len(cache) {
				t.Fatalf("row %d did not allocate slots for all original methods", rowID)
			}
			for i, want := range cache {
				if box.methods[i] != want {
					t.Fatalf("row %d slot %d was populated ahead of demand", rowID, i)
				}
			}
			steps = append(steps, fmt.Sprintf("%s/%d/%t/%t", strings.Join(observed, ","), box.inst.expandedMethods, box.inst.ctxt != nil, box.stateHas(hasMethods)))
		}
		if got := strings.Join(steps, "|"); got != row.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", rowID, row, got, row.Want)
		}
	}
}
