package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"unsafe"
)

type Score uint64

type Target struct {
	Padding byte
	Goal    Score `role:"target"`
	hidden  int
}
type Middle struct {
	Pad byte
	Target
}
type Deep struct {
	Pad byte
	*Middle
}
type Shallow struct {
	Target
	Goal string
}
type Left struct{ Target }
type Right struct{ *Target }
type Diamond struct {
	Left
	Right
	Deep
}
type Cycle struct {
	*Cycle
	Target
}
type Blanks struct {
	_ byte
	_ int
}

type outcome struct {
	field reflect.StructField
	found bool
	panic string
}

func observe(t reflect.Type, name string) (out outcome) {
	defer func() {
		if raised := recover(); raised != nil {
			if message, ok := raised.(string); ok {
				out.panic = message
			} else {
				out.panic = fmt.Sprintf("unexpected panic type %T", raised)
			}
		}
	}()
	out.field, out.found = t.FieldByName(name)
	return out
}

func matches(got, want outcome) bool {
	a, b := got.field, want.field
	return got.found == want.found && got.panic == want.panic &&
		a.Name == b.Name && a.PkgPath == b.PkgPath && a.Type == b.Type &&
		a.Tag == b.Tag && a.Offset == b.Offset && a.Anonymous == b.Anonymous &&
		slices.Equal(a.Index, b.Index)
}

func main() {
	var leaf Target
	var shallow Shallow
	goal := reflect.StructField{Name: "Goal", Type: reflect.TypeFor[Score](),
		Tag: `role:"target"`, Offset: unsafe.Offsetof(leaf.Goal), Index: []int{1, 1, 1}}
	cycled := goal
	cycled.Index = []int{1, 1}
	fixtures := []struct {
		typ  reflect.Type
		name string
		want outcome
	}{
		{reflect.TypeFor[Deep](), "Goal", outcome{field: goal, found: true}},
		{reflect.TypeFor[Deep](), "hidden", outcome{field: reflect.StructField{
			Name: "hidden", Type: reflect.TypeFor[int](), PkgPath: "main",
			Offset: unsafe.Offsetof(leaf.hidden), Index: []int{1, 1, 2}}, found: true}},
		{reflect.TypeFor[Shallow](), "Goal", outcome{field: reflect.StructField{
			Name: "Goal", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(shallow.Goal),
			Index: []int{1}}, found: true}},
		{reflect.TypeFor[Diamond](), "Goal", outcome{}},
		{reflect.TypeFor[Cycle](), "Goal", outcome{field: cycled, found: true}},
		{reflect.TypeFor[Blanks](), "_", outcome{field: reflect.StructField{
			Name: "_", Type: reflect.TypeFor[byte](), PkgPath: "main", Index: []int{0}}, found: true}},
		{reflect.TypeFor[Deep](), "", outcome{}},
		{reflect.TypeFor[*Deep](), "", outcome{panic: "reflect: FieldByName of non-struct type *main.Deep"}},
	}
	for _, probe := range []struct {
		name string
		run  func(reflect.Type, string) outcome
		want int
	}{
		{"pinned method", observe, 0},
		{"stop after one embedded level", func(t reflect.Type, name string) outcome {
			out := observe(t, name)
			if out.found && len(out.field.Index) > 2 {
				return outcome{}
			}
			return out
		}, 2},
		{"omit the embedding index prefix", func(t reflect.Type, name string) outcome {
			out := observe(t, name)
			if out.found && len(out.field.Index) > 1 {
				out.field.Index = []int{out.field.Index[len(out.field.Index)-1]}
			}
			return out
		}, 3},
		{"add parent offsets to the field offset", func(t reflect.Type, name string) outcome {
			out := observe(t, name)
			if out.found {
				for _, index := range out.field.Index[:len(out.field.Index)-1] {
					field := t.Field(index)
					out.field.Offset += field.Offset
					t = field.Type
					if t.Kind() == reflect.Pointer {
						t = t.Elem()
					}
				}
			}
			return out
		}, 3},
		{"return the first available embedded match after ambiguity", func(t reflect.Type, name string) outcome {
			out := observe(t, name)
			if !out.found && out.panic == "" {
				for i := range t.NumField() {
					field := t.Field(i)
					if field.Anonymous && field.Type.Kind() == reflect.Struct {
						if candidate := observe(field.Type, name); candidate.found {
							candidate.field.Index = append([]int{i}, candidate.field.Index...)
							return candidate
						}
					}
				}
			}
			return out
		}, 1},
		{"check empty name before receiver kind", func(t reflect.Type, name string) outcome {
			if name == "" {
				return outcome{}
			}
			return observe(t, name)
		}, 1},
	} {
		mismatches := 0
		for _, fixture := range fixtures {
			if !matches(probe.run(fixture.typ, fixture.name), fixture.want) {
				mismatches++
			}
		}
		if mismatches != probe.want {
			log.Fatalf("%s: %d mismatches, want %d", probe.name, mismatches, probe.want)
		}
		fmt.Printf("%s: %d mismatches\n", probe.name, mismatches)
	}
}
