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

type goLeanCastM interface{ M() }
type goLeanCastBoth interface {
	M()
	N()
}
type goLeanCastN interface{ N() }
type goLeanCastValue int

func (goLeanCastValue) M() {}

type goLeanCastPointer int

func (*goLeanCastPointer) M() {}

type goLeanCastValueBoth int

func (goLeanCastValueBoth) M() {}
func (goLeanCastValueBoth) N() {}

type goLeanNamedBoolPointer *bool

func TestGoLeanCastMetadata(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[any](), reflect.TypeFor[goLeanCastM](), reflect.TypeFor[goLeanCastBoth](),
		reflect.TypeFor[bool](), reflect.TypeFor[string](), reflect.TypeFor[float64](), reflect.TypeFor[map[string]any](), reflect.TypeFor[[]any](),
		reflect.TypeFor[goLeanCastValue](), reflect.TypeFor[goLeanCastPointer](), reflect.TypeFor[goLeanCastValueBoth](),
		reflect.TypeFor[int](), reflect.TypeFor[*bool](), reflect.TypeFor[*goLeanCastValue](), reflect.TypeFor[*goLeanCastPointer](),
		reflect.TypeFor[*any](), reflect.TypeFor[goLeanNamedBoolPointer](), reflect.TypeFor[*string](), reflect.TypeFor[*float64](),
		reflect.TypeFor[*map[string]any](), reflect.TypeFor[*[]any](), reflect.TypeFor[goLeanCastN](),
	}
	ids := make(map[reflect.Type]int, len(types))
	for i, typ := range types {
		ids[typ] = i
	}
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_CAST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for i := 0; ; i++ {
		var r struct {
			From, To, Req, Mask, Marshal int
			Want                         string
		}
		if err := dec.Decode(&r); err == io.EOF && i == 61952 {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		from, to, req := types[r.From], types[r.To], types[r.Req]
		marshal := r.Marshal != 0
		castable := castableTo(from, to)
		assertion := func() (result int) {
			defer func() {
				if p := recover(); p != nil {
					want := fmt.Sprintf("input type %v must be an interface type or an unnamed pointer type", to)
					result = 2
					if marshal {
						want = fmt.Sprintf("input type %v must be an interface type, an unnamed pointer type, or a non-pointer type", to)
						result = 1
					}
					if p != want {
						t.Fatalf("row %d: wrong cast panic %q", i, p)
					}
				}
			}()
			assertCastableTo(to, marshal)
			return 0
		}()
		v := newAddressableValue(from)
		if v.Type() != from {
			t.Fatalf("row %d: new value has wrong type", i)
		}
		cast := "-"
		if castable {
			value := v.castTo(to)
			if value.Type() != to {
				t.Fatalf("row %d: cast returned wrong type", i)
			}
			switch to.Kind() {
			case reflect.Interface:
				cast = "2"
				if value.IsNil() || value.Elem().Type() != reflect.PointerTo(from) || value.Elem().Pointer() != v.Addr().Pointer() {
					t.Fatalf("row %d: interface cast does not retain source address", i)
				}
			case reflect.Pointer:
				cast = "1"
				if value.Pointer() != v.Addr().Pointer() {
					t.Fatalf("row %d: pointer cast does not retain source address", i)
				}
			default:
				cast = "0"
				if !value.CanAddr() || value.Addr().Pointer() != v.Addr().Pointer() {
					t.Fatalf("row %d: value cast does not retain source address", i)
				}
			}
		}
		var targets []reflect.Type
		for position, id := range []int{0, 1, 2, 21} {
			if r.Mask&(1<<position) != 0 {
				targets = append(targets, types[id])
			}
		}
		need, ok := implements(from, req)
		got := fmt.Sprintf("%d|%d|%s|%d|%d|%d|%d|%d|%d|%d|%d", bit(castable), assertion, cast, bit(castableToFromAny(to)),
			bit(need), bit(ok), bit(implementsAny(from, targets...)), bit(v.forcedAddr), bit(v.CanAddr()), bit(v.IsZero()), ids[v.Type()])
		if got != r.Want {
			t.Fatalf("row %d (%v to %v, needs %v): Go %q, Lean %q", i, from, to, req, got, r.Want)
		}
	}
}
