package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedFloat float32
type namedComplex complex128
type sampleInterface interface{ sample() }

func (namedFloat) sample() {}

type sampleFields struct {
	Public namedComplex
	hidden namedFloat
}

type descriptor struct {
	id, kind      int
	static, slice reflect.Type
	typeFor       func() reflect.Type
	asAny         func() any
}

func describe[T any](id, kind int) descriptor {
	return descriptor{
		id: id, kind: kind, static: reflect.ValueOf((*T)(nil)).Type().Elem(),
		slice:   reflect.ValueOf((*[]T)(nil)).Type().Elem(),
		typeFor: reflect.TypeFor[T],
		asAny:   func() any { var z T; return z },
	}
}

func catalog() []descriptor {
	return []descriptor{
		describe[bool](1, 1), describe[int](2, 2), describe[int8](3, 3), describe[int16](4, 4),
		describe[int32](5, 5), describe[int64](6, 6), describe[uint](7, 7), describe[uint8](8, 8),
		describe[uint16](9, 9), describe[uint32](10, 10), describe[uint64](11, 11),
		describe[uintptr](12, 12), describe[float32](13, 13), describe[float64](14, 14),
		describe[complex64](15, 15), describe[complex128](16, 16), describe[[4]int](17, 17),
		describe[chan int](18, 18), describe[func()](19, 19), describe[sampleInterface](20, 20),
		describe[map[string]int](21, 21), describe[*int](22, 22), describe[[]byte](23, 23),
		describe[string](24, 24), describe[sampleFields](25, 25), describe[unsafe.Pointer](26, 26),
		describe[namedFloat](27, 13), describe[namedComplex](28, 16), describe[any](29, 20),
	}
}

func sliceIdentity(d descriptor, shape int, all []descriptor) string {
	switch shape {
	case 2:
		var panicValue any
		func() {
			defer func() { panicValue = recover() }()
			reflect.SliceOf(nil)
		}()
		if panicValue == nil {
			panic("SliceOf(nil) did not panic")
		}
		return "-"
	case 0:
		got := reflect.SliceOf(d.static)
		if got != d.slice || reflect.SliceOf(d.static) != got || got.Elem() != d.static || got.Name() != "" {
			panic(fmt.Sprintf("SliceOf did not reuse the identity for []%v", d.static))
		}
		for _, other := range all {
			if other.id != d.id && got == other.slice {
				panic("SliceOf merged distinct element identities")
			}
		}
		return fmt.Sprintf("s.%d", d.id)
	default:
		length := d.id + 37
		element := reflect.ArrayOf(length, d.static)
		got := reflect.SliceOf(element)
		if got.Kind() != reflect.Slice || got.Elem() != element || got.Name() != "" ||
			got.String() != "[]"+element.String() || reflect.SliceOf(element) != got ||
			reflect.MakeSlice(got, 1, 1).Index(0).Type() != element {
			panic(fmt.Sprintf("SliceOf did not create an equivalent []%v", element))
		}
		return fmt.Sprintf("s.a%d.%d", length, d.id)
	}
}

func typeIdentity(d descriptor, box int, named reflect.Type) string {
	var v any
	var want reflect.Type
	id := d.id
	switch {
	case box == 1:
		v = d.asAny()
		if d.kind != 20 {
			want = d.static
		}
	case box == 2 && d.id == 20:
		var iface sampleInterface = namedFloat(7)
		v, want, id = iface, named, 27
	}
	got := reflect.TypeOf(v)
	if got != want {
		panic(fmt.Sprintf("TypeOf(%#v) = %v, want %v", v, got, want))
	}
	if got == nil {
		return "-"
	}
	return fmt.Sprint(id)
}

func selectedValue(d descriptor, route int) reflect.Value {
	t := d.static
	switch route {
	case 0:
		return reflect.Value{}
	case 1:
		return reflect.Zero(t)
	case 2:
		return reflect.New(t).Elem()
	case 3:
		return reflect.MakeSlice(d.slice, 1, 1).Index(0)
	case 4:
		return reflect.Zero(reflect.ArrayOf(1, t)).Index(0)
	case 5:
		return reflect.New(reflect.ArrayOf(1, t)).Elem().Index(0)
	case 6:
		m := reflect.MakeMap(reflect.MapOf(reflect.ValueOf("").Type(), t))
		k := reflect.ValueOf("key")
		m.SetMapIndex(k, reflect.Zero(t))
		return m.MapIndex(k)
	case 7:
		if d.id == 27 {
			return reflect.ValueOf(&sampleFields{}).Elem().Field(1)
		}
		return reflect.New(reflect.StructOf([]reflect.StructField{{Name: "Exported", Type: t}})).Elem().Field(0)
	default:
		return reflect.New(reflect.StructOf([]reflect.StructField{{Name: "hidden", PkgPath: "fixture", Type: t}})).Elem().Field(0)
	}
}

func run() error {
	all := catalog()
	real := reflect.ValueOf(sampleFields{}).Type()
	fields := []reflect.StructField{
		real.Field(0), real.Field(1), {Name: "hidden"}, {Name: "Exported", PkgPath: "fixture"}, {},
	}
	var input strings.Builder
	var wants []string
	for _, d := range all {
		static := d.typeFor()
		if static != d.static || d.typeFor() != static || int(static.Kind()) != d.kind {
			return fmt.Errorf("TypeFor descriptor %d returned the wrong static type", d.id)
		}
		for shape := range 3 {
			slice := sliceIdentity(d, shape, all)
			for box := range 3 {
				dynam := typeIdentity(d, box, all[26].static)
				for route := range 9 {
					v := selectedValue(d, route)
					if (route != 0 && int(v.Kind()) != d.kind) || (route == 0 && v.IsValid()) {
						return fmt.Errorf("fixture produced the wrong kind for %d/%d", d.id, route)
					}
					addr := v.CanAddr()
					if addr && v.Addr().Elem().Type() != d.static {
						return fmt.Errorf("addressable value had the wrong referent for %d/%d", d.id, route)
					}
					for n, f := range fields {
						fmt.Fprintf(&input, "%d %d %d %d %d %d\n", d.id, d.kind, shape, box, route, n)
						wants = append(wants, fmt.Sprintf("%s|%s|%d|%t|%t|%t|%t",
							slice, dynam, d.id, f.IsExported(), addr, v.CanComplex(), v.CanFloat()))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-capabilities", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
