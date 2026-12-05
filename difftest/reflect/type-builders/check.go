package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type named int32

type fixture struct {
	elem, key reflect.Type
	length    int
	direction reflect.ChanDir
}

var typeErrors = map[string]int{
	"reflect: negative length passed to ArrayOf":                     1,
	"reflect.ArrayOf: array size would exceed virtual address space": 2,
	"reflect.ChanOf: element size too large":                         3,
	"reflect.ChanOf: invalid dir":                                    4,
}

func capture(f func() reflect.Type, checkType func(reflect.Type)) (result string) {
	var typ reflect.Type
	func() {
		defer func() {
			if p := recover(); p != nil {
				message := fmt.Sprint(p)
				code := typeErrors[message]
				if strings.HasPrefix(message, "reflect.MapOf: invalid key type ") {
					code = 5
				}
				if code == 0 {
					panic(p)
				}
				result = fmt.Sprintf("e%d", code)
			}
		}()
		typ = f()
	}()
	if result != "" {
		return result
	}
	checkType(typ)
	if typ != f() {
		panic("repeated constructor call did not return identical type")
	}
	return fmt.Sprintf("%s:%d", typ.String(), typ.Size())
}

func observed(f fixture) string {
	common := func(t reflect.Type, kind reflect.Kind) {
		if t.Kind() != kind || t.Elem() != f.elem || t.Name() != "" {
			panic("constructor returned wrong kind, element or name")
		}
	}
	array := capture(func() reflect.Type { return reflect.ArrayOf(f.length, f.elem) }, func(t reflect.Type) {
		common(t, reflect.Array)
		if t.Len() != f.length || t.Align() != f.elem.Align() || t.Comparable() != f.elem.Comparable() {
			panic("array length, alignment or comparability mismatch")
		}
	})
	channel := capture(func() reflect.Type { return reflect.ChanOf(f.direction, f.elem) }, func(t reflect.Type) {
		common(t, reflect.Chan)
		if t.ChanDir() != f.direction {
			panic("channel direction mismatch")
		}
	})
	mapping := capture(func() reflect.Type { return reflect.MapOf(f.key, f.elem) }, func(t reflect.Type) {
		common(t, reflect.Map)
		if t.Key() != f.key {
			panic("map key mismatch")
		}
	})
	pointer := capture(func() reflect.Type { return reflect.PointerTo(f.elem) }, func(t reflect.Type) {
		common(t, reflect.Pointer)
	})
	alias := capture(func() reflect.Type { return reflect.PtrTo(f.elem) }, func(t reflect.Type) {
		common(t, reflect.Pointer)
		if t != reflect.PointerTo(f.elem) {
			panic("PtrTo did not preserve PointerTo identity")
		}
	})
	return strings.Join([]string{array, channel, mapping, pointer, alias}, "|")
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func run() error {
	types := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[named](), reflect.TypeFor[struct{}](),
		reflect.TypeFor[[]byte](), reflect.TypeFor[map[int]string](), reflect.TypeFor[func()](),
		reflect.TypeFor[<-chan int](), reflect.TypeFor[chan<- int](), reflect.TypeFor[*string](),
		reflect.TypeFor[[65535]byte](), reflect.TypeFor[[65536]byte](),
		reflect.TypeFor[struct{ P *int }](), reflect.TypeFor[struct{ S []byte }](),
	}
	var fixtures []fixture
	for _, elem := range types {
		for _, key := range types {
			for dir := -1; dir <= 4; dir++ {
				fixtures = append(fixtures, fixture{elem, key, dir, reflect.ChanDir(dir)})
			}
		}
	}
	fixtures = append(fixtures, fixture{reflect.TypeFor[[4]byte](), types[0], math.MaxInt, reflect.BothDir})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			fixtures = append(fixtures, fixture{types[random.IntN(len(types))], types[random.IntN(len(types))],
				random.IntN(21) - 3, reflect.ChanDir(random.IntN(6) - 1)})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		elem, key := f.elem.String(), f.key.String()
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d", strconv.IntSize, f.length, int(f.direction),
			f.elem.Size(), bit(f.elem.Comparable()), f.key.Size(), bit(f.key.Comparable()), len(elem))
		for _, field := range []string{elem, key} {
			for _, b := range []byte(field) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-builders", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		if want := observed(f); got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	elem := reflect.TypeFor[named]()
	if reflect.ArrayOf(3, elem) != reflect.TypeFor[[3]named]() ||
		reflect.ChanOf(reflect.BothDir, elem) != reflect.TypeFor[chan named]() ||
		reflect.MapOf(reflect.TypeFor[string](), elem) != reflect.TypeFor[map[string]named]() ||
		reflect.PointerTo(elem) != reflect.TypeFor[*named]() ||
		reflect.PtrTo(elem) != reflect.TypeFor[*named]() {
		return fmt.Errorf("constructed type differs from a compiled Go type")
	}
	fmt.Printf("%d deterministic type constructor fixtures matched across five declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
