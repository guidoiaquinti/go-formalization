package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type ConstructEmbed struct{ N int }
type ConstructCall int

func (n ConstructCall) Test() int { return int(n) + 7 }

type constructInterface interface{ Test() int }
type constructPair struct{ A, B int }
type hiddenConstruct[T any] struct{ value T }

func buildTypes() []reflect.Type {
	return []reflect.Type{reflect.TypeFor[byte](), reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[[]byte](), reflect.TypeFor[*int](), reflect.TypeFor[struct{}](), reflect.TypeFor[string]()}
}

func constructCapture(run func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.TypeAssert" || p.Kind != reflect.Invalid {
				panic(p)
			}
			result = "!invalid"
		case error:
			switch p.Error() {
			case "runtime error: unsafe.Slice: len out of range":
				result = "!negative"
			case "runtime error: unsafe.Slice: ptr is nil and len is not zero":
				result = "!nil-pointer"
			default:
				panic(p)
			}
		case string:
			switch {
			case p == "reflect.TypeAssert: cannot return value obtained from unexported field or method":
				result = "!readonly"
			case strings.HasSuffix(p, " has no name"):
				result = "!no-name"
			case strings.HasSuffix(p, " has invalid name"):
				result = "!bad-name"
			case strings.HasSuffix(p, " has no type"):
				result = "!no-type"
			case strings.HasPrefix(p, "reflect.StructOf: duplicate field "):
				result = "!duplicates"
			case strings.HasPrefix(p, "reflect.StructOf: fields with different PkgPath "):
				result = "!package"
			case strings.HasPrefix(p, "reflect.StructOf: illegal embedded field type "):
				result = "!embedded-pointer"
			case p == "reflect: embedded type with methods not implemented if type is not first field":
				result = "!embedded-method-first"
			case p == "reflect: embedded type with methods not implemented if there is more than one field":
				result = "!embedded-method-extra"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return run()
}

func observeStruct(mode, a, b int, types []reflect.Type) string {
	x, y := reflect.StructField{Name: "A", Type: types[a], Offset: 999, Index: []int{99}},
		reflect.StructField{Name: "B", Type: types[b], Offset: 999, Index: []int{99}}
	var fields []reflect.StructField
	var expected reflect.Type
	switch mode {
	case 0:
		expected = reflect.TypeFor[struct{}]()
	case 1:
		fields = []reflect.StructField{x}
	case 2:
		fields = []reflect.StructField{x, y}
	case 3:
		fields = []reflect.StructField{x, {Name: "Z", Type: types[5]}}
	case 4:
		x.Tag = `json:"a"`
		fields = []reflect.StructField{x, y}
	case 5:
		fields = []reflect.StructField{{Name: "ConstructEmbed", Type: reflect.TypeFor[ConstructEmbed](), Anonymous: true}}
		expected = reflect.TypeFor[struct{ ConstructEmbed }]()
	case 6:
		x.Name = ""
		fields = []reflect.StructField{x}
	case 7:
		x.Name = "bad-name"
		fields = []reflect.StructField{x}
	case 8:
		x.Type = nil
		fields = []reflect.StructField{x}
	case 9:
		y.Name = x.Name
		fields = []reflect.StructField{x, y}
	case 10:
		x.Name, x.PkgPath = "a", "first"
		y.Name, y.PkgPath = "b", "second"
		fields = []reflect.StructField{x, y}
	case 11:
		fields = []reflect.StructField{{Name: "ConstructEmbed", Anonymous: true, Type: reflect.TypeFor[**ConstructEmbed]()}}
	case 12, 13:
		m := reflect.StructField{Name: "ConstructCall", Anonymous: true, Type: reflect.TypeFor[*ConstructCall]()}
		if mode == 12 {
			fields = []reflect.StructField{x, m}
		} else {
			fields = []reflect.StructField{m, y}
		}
	}
	return constructCapture(func() string {
		typ := reflect.StructOf(fields)
		if typ.Name() != "" || typ.Kind() != reflect.Struct || typ.NumField() != len(fields) || typ != reflect.StructOf(fields) {
			panic("constructor returned unstable identity or field count")
		}
		if expected != nil && typ != expected {
			panic("StructOf did not reuse compiled struct identity")
		}
		if mode == 4 {
			withoutTag := append([]reflect.StructField(nil), fields...)
			withoutTag[0].Tag = ""
			if reflect.StructOf(withoutTag) == typ {
				panic("struct tag identity was lost")
			}
		}
		offsets := make([]string, len(fields))
		for i, want := range fields {
			got := typ.Field(i)
			if got.Name != want.Name || got.Type != want.Type || got.PkgPath != want.PkgPath || got.Tag != want.Tag ||
				got.Anonymous != want.Anonymous || len(got.Index) != 1 || got.Index[0] != i {
				panic("struct field descriptor mismatch")
			}
			offsets[i] = strconv.FormatUint(uint64(got.Offset), 10)
		}
		return fmt.Sprintf("%d:%d:%t:%s", typ.Size(), typ.Align(), typ.Comparable(), strings.Join(offsets, "."))
	})
}

func ownedSlice[T comparable](id int, nilPtr bool, n int, first, changed T) string {
	backing := [8]T{}
	start := id % 3
	backing[start] = first
	var ptr unsafe.Pointer
	if !nilPtr {
		ptr = unsafe.Pointer(&backing[start])
	}
	return constructCapture(func() string {
		v := reflect.SliceAt(reflect.TypeFor[T](), ptr, n)
		if v.Type() != reflect.TypeFor[[]T]() || v.Len() != n || v.Cap() != n || v.CanSet() || v.IsNil() != nilPtr {
			panic("wrong SliceAt descriptor, dimensions or flags")
		}
		if n > 0 {
			got := v.Interface().([]T)
			if got[0] != first {
				panic("SliceAt did not read the selected owned span")
			}
			got[0] = changed
			if backing[start] != changed {
				panic("SliceAt detached from its backing")
			}
		}
		return fmt.Sprintf("%d:%t:%d", v.Len(), v.IsNil(), id)
	})
}

func observeSlice(id int, nilPtr bool, n int) string {
	x, y := ConstructCall(1), ConstructCall(2)
	switch id {
	case 0:
		return ownedSlice(id, nilPtr, n, uint16(1), uint16(2))
	case 1:
		return ownedSlice(id, nilPtr, n, x, y)
	case 2:
		return ownedSlice(id, nilPtr, n, &x, &y)
	case 3:
		return ownedSlice(id, nilPtr, n, constructPair{1, 2}, constructPair{2, 3})
	default:
		return ownedSlice(id, nilPtr, n, struct{}{}, struct{}{})
	}
}

func staticAssertion[T any](x T, hidden bool) reflect.Value {
	if hidden {
		return reflect.ValueOf(&hiddenConstruct[T]{x}).Elem().Field(0)
	}
	return reflect.ValueOf(&x).Elem()
}

func assertionSource(id, number int, hidden bool) (reflect.Value, any) {
	n := ConstructCall(number)
	switch id {
	case 0:
		return reflect.Value{}, nil
	case 1:
		return staticAssertion(number, hidden), number
	case 2:
		return staticAssertion(n, hidden), n
	case 3:
		return staticAssertion(&n, hidden), &n
	case 4:
		var x any
		return staticAssertion(x, hidden), x
	case 5:
		var x any = (*ConstructCall)(nil)
		return staticAssertion(x, hidden), x
	case 6:
		var x constructInterface = n
		return staticAssertion(x, hidden), x
	case 7:
		v := staticAssertion(n, hidden)
		return v.Method(0), n.Test
	case 8:
		x := []byte{1, 2}
		return staticAssertion(x, hidden), x
	case 9:
		return staticAssertion(true, hidden), true
	default:
		var x []byte
		return staticAssertion(x, hidden), x
	}
}

func assertionResult[T any](v reflect.Value, original any) string {
	x, ok := reflect.TypeAssert[T](v)
	want, wantOK := original.(T)
	if ok != wantOK {
		panic("TypeAssert disagrees with a native assertion")
	}
	if !ok {
		if !reflect.ValueOf(&x).Elem().IsZero() {
			panic("failed assertion returned a nonzero result")
		}
		return "false"
	}
	switch result := any(x).(type) {
	case int:
		if result != any(want).(int) {
			panic("wrong int result")
		}
		return strconv.Itoa(result)
	case ConstructCall:
		if result != any(want).(ConstructCall) {
			panic("wrong named scalar result")
		}
		if v.CanSet() && v.Kind() == reflect.Int {
			before := v.Int()
			v.SetInt(before + 1)
			if int64(result) != before {
				panic("asserted scalar did not retain its copied value")
			}
			v.SetInt(before)
		}
		return strconv.Itoa(int(result))
	case *ConstructCall:
		if result != any(want).(*ConstructCall) {
			panic("wrong pointer identity")
		}
		if result == nil {
			return "ptr:nil"
		}
		return "ptr:live"
	case func() int:
		if result() != any(want).(func() int)() {
			panic("wrong bound callback")
		}
		return fmt.Sprintf("func:%d", result())
	case []byte:
		have := any(want).([]byte)
		if result == nil {
			if have != nil {
				panic("assertion lost non-nil slice")
			}
			return "slice:nil"
		}
		result[0] = 3
		if have[0] != 3 {
			panic("assertion lost backing storage")
		}
		result[0] = 1
		return "slice:1.2"
	case bool:
		if result != any(want).(bool) {
			panic("wrong bool result")
		}
		return strconv.FormatBool(result)
	default:
		panic("unexpected assertion result type")
	}
}

func observeAssertion(src, target, number int, hidden bool) string {
	v, x := assertionSource(src, number, hidden)
	return constructCapture(func() string {
		switch target {
		case 0:
			return assertionResult[any](v, x)
		case 2:
			return assertionResult[int](v, x)
		case 3:
			return assertionResult[ConstructCall](v, x)
		case 4:
			return assertionResult[*ConstructCall](v, x)
		case 5:
			return assertionResult[func() int](v, x)
		case 6:
			return assertionResult[[]byte](v, x)
		case 7:
			return assertionResult[bool](v, x)
		case 9:
			return assertionResult[constructInterface](v, x)
		default:
			return assertionResult[string](v, x)
		}
	})
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	types := buildTypes()
	add := func(mode, a, b, element, nilPtr, n, src, target, hidden, number int) {
		row := fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %d", unsafe.Sizeof(uintptr(0)), unsafe.Alignof(int64(0)),
			mode, a, b, element, nilPtr, n, src, target, hidden, number)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, observeStruct(mode, a, b, types)+"|"+observeSlice(element, nilPtr == 1, n)+"|"+
			observeAssertion(src, target, number, hidden == 1))
	}
	for mode := range 14 {
		for a := range 7 {
			for b := range 7 {
				for n := -1; n <= 5; n++ {
					add(mode, a, b, (a+b)%5, (mode+a)%2, n, (mode+a+b)%11, (mode+n+1)%10, (mode+b)%2, n-2)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(14), random.IntN(7), random.IntN(7), random.IntN(5), random.IntN(2), random.IntN(7)-1,
				random.IntN(11), random.IntN(10), random.IntN(2), random.IntN(1001)-500)
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-build-assert", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic and seeded reflection struct/slice/assert profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
