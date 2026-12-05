package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedFunc func(int, int) (int, int)

type fixture struct {
	inputs, outputs, variadic, tail, mode, x, y int
}

var intType = reflect.TypeFor[int]()

func classify(call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			message := fmt.Sprint(p)
			switch {
			case message == "reflect.FuncOf: last arg of variadic func must be slice":
				result = "e1"
			case message == "reflect.FuncOf: too many arguments":
				result = "e2"
			case message == "reflect: call of MakeFunc with non-Func type":
				result = "e3"
			case strings.Contains(message, "wrong return count"):
				result = "e4"
			case strings.Contains(message, "not assignable"):
				result = "e5"
			case message == "fixture callback panic":
				result = "e6"
			default:
				panic(p)
			}
		}
	}()
	return call()
}

func signature(f fixture) string {
	in := make([]reflect.Type, f.inputs)
	out := make([]reflect.Type, f.outputs)
	shapes := []reflect.Type{intType, reflect.TypeFor[string](), reflect.TypeFor[*int]()}
	for i := range in {
		in[i] = shapes[(f.x+i)%len(shapes)]
	}
	for i := range out {
		out[i] = shapes[(f.y+i)%len(shapes)]
	}
	if len(in) > 0 && f.tail == 1 {
		in[len(in)-1] = reflect.SliceOf(in[len(in)-1])
	}
	variadic := f.variadic == 1
	t := reflect.FuncOf(in, out, variadic)
	if t != reflect.FuncOf(in, out, variadic) || t.Kind() != reflect.Func ||
		t.NumIn() != len(in) || t.NumOut() != len(out) || t.IsVariadic() != variadic {
		panic("function constructor returned inconsistent type metadata")
	}
	for i, item := range in {
		if t.In(i) != item {
			panic("input order or type differs")
		}
	}
	for i, item := range out {
		if t.Out(i) != item {
			panic("output order or type differs")
		}
	}
	return fmt.Sprintf("%d:%d:%d", t.NumIn(), t.NumOut(), f.variadic)
}

func invoke(f fixture) string {
	typ := reflect.TypeFor[func(int, int) int]()
	switch f.mode {
	case 1:
		typ = reflect.TypeFor[func(int, ...int) int]()
	case 2:
		typ = reflect.TypeFor[namedFunc]()
	case 3:
		typ = intType
	}
	calls := 0
	fn := reflect.MakeFunc(typ, func(args []reflect.Value) []reflect.Value {
		calls++
		if len(args) != 2 || args[0].Type() != intType || args[1].Type() != typ.In(1) ||
			args[0].Int() != int64(f.x) {
			panic("callback arguments differ")
		}
		x := int(args[0].Int())
		y := 0
		if f.mode == 1 {
			if args[1].Len() != 1 {
				panic("variadic callback tail differs")
			}
			y = int(args[1].Index(0).Int())
		} else {
			y = int(args[1].Int())
		}
		if y != f.y {
			panic("callback second argument differs")
		}
		switch f.mode {
		case 2:
			return []reflect.Value{reflect.ValueOf(x + y), reflect.ValueOf(x - y)}
		case 4:
			return nil
		case 5:
			return []reflect.Value{reflect.ValueOf("wrong type")}
		case 6:
			panic("fixture callback panic")
		default:
			return []reflect.Value{reflect.ValueOf(x + y)}
		}
	})
	if fn.Type() != typ || fn.Kind() != reflect.Func || fn.IsNil() || calls != 0 {
		panic("invalid function or eagerly invoked callback")
	}
	var result string
	switch f.mode {
	case 1:
		result = strconv.Itoa(fn.Interface().(func(int, ...int) int)(f.x, f.y))
	case 2:
		a, b := fn.Interface().(namedFunc)(f.x, f.y)
		result = fmt.Sprintf("%d,%d", a, b)
	default:
		result = strconv.Itoa(fn.Interface().(func(int, int) int)(f.x, f.y))
	}
	if calls != 1 {
		panic("callback not invoked exactly once")
	}
	return result
}

func run() error {
	var fixtures []fixture
	for _, in := range []int{0, 1, 2, 127, 128, 129} {
		for _, out := range []int{0, 1, 2, 128, 129} {
			for variadic := range 2 {
				for tail := range 2 {
					for mode := range 7 {
						fixtures = append(fixtures, fixture{in, out, variadic, tail, mode, 11, 12})
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			fixtures = append(fixtures, fixture{random.IntN(7), random.IntN(5), random.IntN(2), random.IntN(2),
				random.IntN(7), random.IntN(100), random.IntN(100)})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", f.inputs, f.outputs, f.variadic, f.tail, f.mode, f.x, f.y)
	}
	for i, got := range check.LeanRows("godiff-reflect-function-builders", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		want := classify(func() string { return signature(f) }) + " " + classify(func() string { return invoke(f) })
		if got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	if reflect.FuncOf([]reflect.Type{intType, reflect.TypeFor[[]int]()}, []reflect.Type{intType}, true) !=
		reflect.TypeFor[func(int, ...int) int]() {
		return fmt.Errorf("constructor did not reuse the compiled variadic type identity")
	}
	fmt.Printf("%d deterministic reflection function fixtures matched across two declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
