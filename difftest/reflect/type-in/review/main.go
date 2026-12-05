package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"runtime"
)

type Left int
type Right int
type 非関数 int
type Receiver struct{}

func (*Receiver) Verify(_ Right, _ ...*Left) (Left, Right) { return 0, 0 }

func observed(t reflect.Type, i int) (actual reflect.Type, raised any) {
	defer func() { raised = recover() }()
	return t.In(i), nil
}

func main() {
	fn := reflect.TypeFor[func(Left, Right, ...*Left) (Right, Left)]()
	bound := reflect.TypeOf((*Receiver)(nil).Verify)
	unbound := reflect.TypeOf((*Receiver).Verify)
	left, right, rest := reflect.TypeFor[Left](), reflect.TypeFor[Right](), reflect.TypeFor[[]*Left]()
	cases := []struct {
		typ   reflect.Type
		index int
		want  reflect.Type
	}{
		{fn, 0, left}, {fn, 1, right}, {fn, 2, rest},
		{bound, 0, right}, {bound, 1, rest},
		{unbound, 0, reflect.TypeFor[*Receiver]()}, {unbound, 1, right}, {unbound, 2, rest},
	}
	firstFailures, kindFailures := 0, 0
	for _, c := range cases {
		got, raised := observed(c.typ, c.index)
		if raised != nil || got != c.want {
			log.Fatalf("%v.In(%d) = %v, panic %v, want %v", c.typ, c.index, got, raised, c.want)
		}
		if c.typ.In(0) != c.want {
			firstFailures++
		}
		if c.want.Kind() == reflect.Int && reflect.TypeFor[int]() != c.want {
			kindFailures++
		}
	}
	empty := reflect.TypeFor[func()]()
	fails := []struct {
		typ     reflect.Type
		index   int
		runtime bool
		want    string
	}{
		{empty, -1, true, "runtime error: index out of range [-1]"},
		{empty, 0, true, "runtime error: index out of range [0] with length 0"},
		{fn, -2, true, "runtime error: index out of range [-2]"},
		{fn, 3, true, "runtime error: index out of range [3] with length 3"},
		{fn, math.MaxInt, true, fmt.Sprintf("runtime error: index out of range [%d] with length 3", math.MaxInt)},
		{reflect.TypeFor[非関数](), math.MinInt, false, "reflect: In of non-func type main.非関数"},
		{reflect.TypeFor[*func(int)](), math.MaxInt, false, "reflect: In of non-func type *func(int)"},
	}
	precedenceFailures := 0
	for _, c := range fails {
		got, raised := observed(c.typ, c.index)
		if c.runtime {
			bounds, ok := raised.(runtime.Error)
			if got != nil || !ok || bounds.Error() != c.want {
				log.Fatalf("%v.In(%d): %v, panic %T %v, want runtime.Error %q", c.typ, c.index, got, raised, raised, c.want)
			}
			continue
		}
		if msg, ok := raised.(string); got != nil || !ok || msg != c.want {
			log.Fatalf("%v.In(%d): %v, panic %T %v, want string %q", c.typ, c.index, got, raised, raised, c.want)
		}
		bounds := fmt.Sprintf("runtime error: index out of range [%d]", c.index)
		if c.index >= 0 {
			bounds += " with length 0"
		}
		if bounds != c.want {
			precedenceFailures++
		}
	}
	if firstFailures != 5 || kindFailures != 4 || precedenceFailures != 2 {
		log.Fatalf("mutation failures: first slot %d, kind-only identity %d, bounds-before-kind %d",
			firstFailures, kindFailures, precedenceFailures)
	}
	fmt.Printf("%d controls passed; first slot, kind-only and precedence substitutions failed %d, %d and %d.\n",
		len(cases)+len(fails), firstFailures, kindFailures, precedenceFailures)
}
