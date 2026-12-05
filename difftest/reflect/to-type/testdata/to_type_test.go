package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type toTypeNamedOne int
type toTypeNamedTwo int
type toTypeGeneric[T any] struct{ Value T }

func TestGoLeanToType(t *testing.T) {
	var rows strings.Builder
	integer := reflect.TypeFor[int]()
	stringType := reflect.TypeFor[string]()
	boolean := reflect.TypeFor[bool]()
	inputs := []reflect.Type{
		nil, integer, stringType, boolean, reflect.TypeFor[any](),
		reflect.TypeFor[interface{ String() string }](), reflect.TypeFor[toTypeNamedOne](),
		reflect.TypeFor[toTypeNamedTwo](), reflect.TypeFor[toTypeGeneric[int]](),
		reflect.TypeFor[toTypeGeneric[string]](), reflect.TypeFor[*toTypeNamedOne](),
		reflect.TypeFor[struct{ Number int }](), reflect.TypeFor[struct{ hidden uint16 }](),
		reflect.TypeFor[func(...int) string](), reflect.TypeFor[map[string]int](),
		reflect.TypeFor[chan<- *int](), reflect.TypeFor[[7]byte](), reflect.TypeFor[[]byte](),
	}
	for _, element := range []reflect.Type{integer, stringType, boolean, reflect.TypeFor[toTypeNamedOne]()} {
		inputs = append(inputs,
			reflect.PointerTo(element), reflect.PointerTo(reflect.PointerTo(element)), reflect.SliceOf(element),
			reflect.ArrayOf(0, element), reflect.ArrayOf(17, element),
			reflect.MapOf(stringType, element), reflect.ChanOf(reflect.RecvDir, element),
			reflect.FuncOf([]reflect.Type{reflect.SliceOf(element)}, []reflect.Type{boolean}, true),
			reflect.StructOf([]reflect.StructField{{Name: "F", Type: element, Tag: `probe:"x"`}}))
	}
	inputs = append(inputs, nil, integer, reflect.PointerTo(integer))
	ids := map[reflect.Type]int{}
	id := func(typ reflect.Type) int {
		if typ == nil {
			return 0
		}
		if prior, ok := ids[typ]; ok {
			return prior
		}
		next := len(ids) + 1
		ids[typ] = next
		return next
	}
	for _, input := range inputs {
		expected := id(input)
		got, sameDescriptor := reflect.GoLeanToType(input)
		if !sameDescriptor || got != input {
			t.Fatalf("input %v: got %v, descriptor retained=%t", input, got, sameDescriptor)
		}
		if got == nil {
			fmt.Fprintf(&rows, "%d|nil interface\n", expected)
		} else {
			fmt.Fprintf(&rows, "%d|rtype:%d\n", expected, id(got))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TO_TYPE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
