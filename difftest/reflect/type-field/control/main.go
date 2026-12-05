package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"slices"
	"unsafe"
)

type measure uint64
type counter uint64
type Embedded struct{ Padding byte }

type record struct {
	First  byte
	hidden measure `json:"hidden"`
	Embedded
	Last counter `unit:"count"`
}

type result struct {
	field reflect.StructField
	panic string
}

func readField(t reflect.Type, i int) (out result) {
	defer func() {
		if raised := recover(); raised != nil {
			if message, ok := raised.(string); ok {
				out.panic = message
			} else {
				out.panic = fmt.Sprintf("unexpected panic type %T", raised)
			}
		}
	}()
	return result{field: t.Field(i)}
}

func matches(got, want result) bool {
	a, b := got.field, want.field
	return got.panic == want.panic &&
		a.Name == b.Name && a.PkgPath == b.PkgPath && a.Type == b.Type &&
		a.Tag == b.Tag && a.Offset == b.Offset && a.Anonymous == b.Anonymous &&
		slices.Equal(a.Index, b.Index)
}

func main() {
	var example record
	typ := reflect.TypeFor[record]()
	wideFields := make([]reflect.StructField, 257)
	for i := range wideFields {
		wideFields[i] = reflect.StructField{Name: fmt.Sprintf("F%d", i), Type: reflect.TypeFor[byte]()}
	}
	wide := reflect.StructOf(wideFields)
	fixtures := []struct {
		typ   reflect.Type
		index int
		want  result
	}{
		{typ, 0, result{field: reflect.StructField{Name: "First", Type: reflect.TypeFor[byte](),
			Offset: unsafe.Offsetof(example.First), Index: []int{0}}}},
		{typ, 1, result{field: reflect.StructField{Name: "hidden", Type: reflect.TypeFor[measure](),
			Offset: unsafe.Offsetof(example.hidden), Index: []int{1}, PkgPath: "main", Tag: `json:"hidden"`}}},
		{typ, 2, result{field: reflect.StructField{Name: "Embedded", Type: reflect.TypeFor[Embedded](),
			Offset: unsafe.Offsetof(example.Embedded), Index: []int{2}, Anonymous: true}}},
		{typ, 3, result{field: reflect.StructField{Name: "Last", Type: reflect.TypeFor[counter](),
			Offset: unsafe.Offsetof(example.Last), Index: []int{3}, Tag: `unit:"count"`}}},
		{wide, 255, result{field: reflect.StructField{Name: "F255", Type: reflect.TypeFor[byte](),
			Offset: 255, Index: []int{255}}}},
		{wide, 256, result{field: reflect.StructField{Name: "F256", Type: reflect.TypeFor[byte](),
			Offset: 256, Index: []int{256}}}},
		{typ, -1, result{panic: "reflect: Field index out of bounds"}},
		{wide, 257, result{panic: "reflect: Field index out of bounds"}},
		{reflect.TypeFor[int](), -1, result{panic: "reflect: Field of non-struct type int"}},
		{reflect.TypeFor[*record](), math.MinInt, result{panic: "reflect: Field of non-struct type *main.record"}},
	}
	mutateField := func(change func(*reflect.StructField, int)) func(reflect.Type, int) result {
		return func(t reflect.Type, i int) result {
			out := readField(t, i)
			if out.panic == "" {
				change(&out.field, i)
			}
			return out
		}
	}
	for _, probe := range []struct {
		name string
		run  func(reflect.Type, int) result
		want int
	}{
		{"pinned method", readField, 0},
		{"return the field index as offset", mutateField(func(f *reflect.StructField, i int) {
			f.Offset = uintptr(i)
		}), 3},
		{"erase named type identity", mutateField(func(f *reflect.StructField, _ int) {
			if f.Type.Kind() == reflect.Uint64 {
				f.Type = reflect.TypeFor[uint64]()
			}
		}), 2},
		{"omit the owning package", mutateField(func(f *reflect.StructField, _ int) {
			f.PkgPath = ""
		}), 1},
		{"omit the tag", mutateField(func(f *reflect.StructField, _ int) {
			f.Tag = ""
		}), 2},
		{"expand an embedded field index path", mutateField(func(f *reflect.StructField, i int) {
			if f.Anonymous {
				f.Index = []int{i, 0}
			}
		}), 1},
		{"truncate the index to a byte", mutateField(func(f *reflect.StructField, i int) {
			f.Index = []int{int(uint8(i))}
		}), 1},
		{"check negative index before type kind", func(t reflect.Type, i int) result {
			if i < 0 {
				return result{panic: "reflect: Field index out of bounds"}
			}
			return readField(t, i)
		}, 2},
	} {
		mismatches := 0
		for _, fixture := range fixtures {
			if !matches(probe.run(fixture.typ, fixture.index), fixture.want) {
				mismatches++
			}
		}
		if mismatches != probe.want {
			log.Fatalf("%s: %d mismatches, want %d", probe.name, mismatches, probe.want)
		}
		fmt.Printf("%s: %d mismatches\n", probe.name, mismatches)
	}
}
