package main

import (
	"fmt"
	"log"
	"reflect"
)

type emit chan<- int
type name int

type result struct {
	code reflect.ChanDir
	text string
}

func observe(t reflect.Type) (out result) {
	defer func() {
		if panicValue := recover(); panicValue != nil {
			if message, ok := panicValue.(string); ok {
				out.text = message
			} else {
				out.text = fmt.Sprintf("unexpected panic type %T", panicValue)
			}
		}
	}()
	return result{code: t.ChanDir()}
}

func main() {
	fixtures := []struct {
		typ  reflect.Type
		want result
	}{
		{reflect.TypeFor[<-chan bool](), result{code: 1}},
		{reflect.TypeFor[emit](), result{code: 2}},
		{reflect.TypeFor[chan int](), result{code: 3}},
		{reflect.TypeFor[chan<- <-chan int](), result{code: 2}},
		{reflect.TypeFor[<-chan chan<- int](), result{code: 1}},
		{reflect.TypeFor[int](), result{text: "reflect: ChanDir of non-chan type int"}},
		{reflect.TypeFor[name](), result{text: "reflect: ChanDir of non-chan type main.name"}},
		{reflect.TypeFor[*emit](), result{text: "reflect: ChanDir of non-chan type *main.emit"}},
	}
	for _, probe := range []struct {
		name string
		run  func(reflect.Type) result
		want int
	}{
		{"pinned method", observe, 0},
		{"reverse directional flags", func(t reflect.Type) result {
			out := observe(t)
			if out.code == 1 || out.code == 2 {
				out.code ^= 3
			}
			return out
		}, 4},
		{"project nested element direction", func(t reflect.Type) result {
			if t.Kind() == reflect.Chan && t.Elem().Kind() == reflect.Chan {
				return observe(t.Elem())
			}
			return observe(t)
		}, 2},
		{"report kind instead of type name", func(t reflect.Type) result {
			if t.Kind() != reflect.Chan {
				return result{text: "reflect: ChanDir of non-chan type " + t.Kind().String()}
			}
			return observe(t)
		}, 2},
		{"return bidirectional for nonchannels", func(t reflect.Type) result {
			if t.Kind() != reflect.Chan {
				return result{code: 3}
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
