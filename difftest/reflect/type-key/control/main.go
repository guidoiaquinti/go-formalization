package main

import (
	"fmt"
	"log"
	"reflect"
)

type label int
type count int
type catalog map[label]count
type bucket[K comparable, V any] map[K]V

type result struct {
	key   reflect.Type
	panic string
}

func observe(t reflect.Type) (out result) {
	defer func() {
		if caught := recover(); caught != nil {
			if message, ok := caught.(string); ok {
				out.panic = message
			} else {
				out.panic = fmt.Sprintf("unexpected panic type %T", caught)
			}
		}
	}()
	return result{key: t.Key()}
}

func main() {
	fixtures := []struct {
		typ  reflect.Type
		want result
	}{
		{reflect.TypeFor[catalog](), result{key: reflect.TypeFor[label]()}},
		{reflect.TypeFor[map[label][]byte](), result{key: reflect.TypeFor[label]()}},
		{reflect.TypeFor[map[count]label](), result{key: reflect.TypeFor[count]()}},
		{reflect.TypeFor[bucket[[2]string, bool]](), result{key: reflect.TypeFor[[2]string]()}},
		{reflect.TypeFor[*catalog](), result{panic: "reflect: Key of non-map type *main.catalog"}},
		{reflect.TypeFor[[]catalog](), result{panic: "reflect: Key of non-map type []main.catalog"}},
		{reflect.TypeFor[count](), result{panic: "reflect: Key of non-map type main.count"}},
	}
	for _, probe := range []struct {
		name string
		run  func(reflect.Type) result
		want int
	}{
		{"pinned method", observe, 0},
		{"return the element instead of the key", func(t reflect.Type) result {
			if t.Kind() == reflect.Map {
				return result{key: t.Elem()}
			}
			return observe(t)
		}, 4},
		{"erase named integer key identity", func(t reflect.Type) result {
			out := observe(t)
			if out.key != nil && out.key.Kind() == reflect.Int {
				out.key = reflect.TypeFor[int]()
			}
			return out
		}, 3},
		{"accept pointers to maps", func(t reflect.Type) result {
			if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Map {
				return observe(t.Elem())
			}
			return observe(t)
		}, 1},
		{"report kind instead of type name", func(t reflect.Type) result {
			if t.Kind() != reflect.Map {
				return result{panic: "reflect: Key of non-map type " + t.Kind().String()}
			}
			return observe(t)
		}, 3},
	} {
		mismatches := 0
		for _, fixture := range fixtures {
			if probe.run(fixture.typ) != fixture.want {
				mismatches++
			}
		}
		if mismatches != probe.want {
			log.Fatalf("%s: %d mismatches, want %d", probe.name, mismatches, probe.want)
		}
		fmt.Printf("%s: %d mismatches\n", probe.name, mismatches)
	}
}
