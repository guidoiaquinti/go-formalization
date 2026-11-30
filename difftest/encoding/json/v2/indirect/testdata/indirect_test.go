package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

type goLeanIndirectLeaf struct {
	Number int
	Flag   bool
}
type goLeanIndirectRoot struct {
	Leaf   *goLeanIndirectLeaf
	Number int
}

func TestGoLeanIndirect(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_INDIRECT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var r struct {
			Mode, Present, Forced, Alloc int
			Path                         []int
			Want                         string
		}
		if err := dec.Decode(&r); err == io.EOF && i == 280 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		fixture := func() (addressableValue, func() *goLeanIndirectRoot) {
			var root *goLeanIndirectRoot
			var view reflect.Value
			if r.Mode == 0 || r.Mode == 1 || r.Mode == 2 || r.Mode == 5 {
				root = &goLeanIndirectRoot{Number: 41}
				if r.Present != 0 {
					root.Leaf = &goLeanIndirectLeaf{Number: 73, Flag: true}
				}
			}
			switch r.Mode {
			case 0:
				view = reflect.ValueOf(*root)
			case 1:
				view = reflect.ValueOf(root).Elem()
			case 2, 3:
				view = reflect.ValueOf(root)
			case 4, 5:
				view = reflect.ValueOf(&root).Elem()
			}
			return addressableValue{view, r.Forced != 0}, func() *goLeanIndirectRoot { return root }
		}
		receipt := func(view addressableValue, root *goLeanIndirectRoot) string {
			kind := "invalid"
			value := 0
			if view.IsValid() {
				switch view.Type() {
				case reflect.TypeFor[goLeanIndirectRoot]():
					kind = "root"
				case reflect.TypeFor[goLeanIndirectLeaf]():
					kind = "leaf"
				case reflect.TypeFor[*goLeanIndirectRoot]():
					kind = "root pointer"
					if view.IsNil() {
						kind = "nil root"
					}
				case reflect.TypeFor[*goLeanIndirectLeaf]():
					kind = "leaf pointer"
					if view.IsNil() {
						kind = "nil leaf"
					}
				case reflect.TypeFor[int]():
					kind = "number"
					value = int(view.Int())
				case reflect.TypeFor[bool]():
					kind = "boolean"
					if view.Bool() {
						value = 1
					}
				default:
					t.Fatalf("row %d: unexpected reflected type %v", i, view.Type())
				}
			}
			return fmt.Sprintf("%s:%t:%t:%t:%d:%t:%t", kind, view.forcedAddr, view.CanAddr(), view.CanSet(), value, root != nil, root != nil && root.Leaf != nil)
		}
		original, root := fixture()
		first := receipt(original.indirect(r.Alloc != 0), root())
		original, root = fixture()
		field := original.fieldByIndex(r.Path, r.Alloc != 0)
		result := receipt(field, root())
		currentRoot := root()
		if len(r.Path) > 0 && field.IsValid() && field.Kind() == reflect.Int && field.CanSet() {
			field.SetInt(909)
			switch r.Path[0] {
			case 1:
				if currentRoot.Number != 909 {
					t.Fatalf("row %d: detached root field", i)
				}
			case 0:
				if currentRoot.Leaf.Number != 909 {
					t.Fatalf("row %d: detached leaf field", i)
				}
			}
		}
		if got := first + "|" + result; got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", i, got, r.Want)
		}
	}
}
