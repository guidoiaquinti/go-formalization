package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"runtime"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type named int
type cell struct {
	N int
	S string
}

type methods interface {
	Visible()
	hidden()
}

type fixture struct {
	typeID int
	atNil  bool
	method reflect.Method
}

type factory func() (reflect.Value, reflect.Value)

func typed[T any](sample T) factory {
	return func() (reflect.Value, reflect.Value) {
		storage := new(T)
		return reflect.ValueOf(storage), reflect.ValueOf(sample)
	}
}

func catch(makeValue func() reflect.Value) (value reflect.Value, failure any) {
	defer func() { failure = recover() }()
	return makeValue(), nil
}

func checkPtr(t reflect.Type, ptr reflect.Value) {
	if ptr.Kind() != reflect.Pointer || ptr.Type() != reflect.PointerTo(t) || ptr.CanAddr() || ptr.CanSet() {
		panic("pointer result has unexpected type or flags")
	}
}

func observe(f fixture, types []factory) string {
	exported := 0
	if f.method.IsExported() {
		exported = 1
	}
	if f.typeID < 0 {
		_, newErr := catch(func() reflect.Value { return reflect.New(nil) })
		_, atErr := catch(func() reflect.Value { return reflect.NewAt(nil, nil) })
		if fmt.Sprint(newErr) != "reflect: New(nil)" {
			panic("unexpected New(nil) result")
		}
		if _, ok := atErr.(*runtime.TypeAssertionError); !ok {
			panic("NewAt(nil, nil) did not reject the nil type")
		}
		return fmt.Sprintf("e1 e2 %d", exported)
	}
	backing, sample := types[f.typeID]()
	elem := backing.Type().Elem()
	fresh := reflect.New(elem)
	checkPtr(elem, fresh)
	if fresh.IsNil() || !fresh.Elem().IsZero() || !fresh.Elem().CanAddr() || !fresh.Elem().CanSet() {
		panic("New did not produce writable zero storage")
	}
	if elem.Size() > 0 && fresh.UnsafePointer() == backing.UnsafePointer() {
		panic("New reused the live backing object's address")
	}
	var addr unsafe.Pointer
	address := 0
	if !f.atNil {
		addr = backing.UnsafePointer()
		address = 1
	}
	at := reflect.NewAt(elem, addr)
	checkPtr(elem, at)
	if at.UnsafePointer() != addr {
		panic("NewAt did not preserve the pointer")
	}
	if f.atNil {
		if !at.IsNil() || at.Elem().IsValid() {
			panic("NewAt did not preserve a typed nil pointer")
		}
	} else {
		target := at.Elem()
		if !target.CanAddr() || !target.CanSet() {
			panic("NewAt did not produce an addressable writable element")
		}
		target.Set(sample)
		if !reflect.DeepEqual(backing.Elem().Interface(), sample.Interface()) || !fresh.Elem().IsZero() {
			panic("NewAt did not write the supplied backing object independently of New")
		}
	}
	return fmt.Sprintf("%d:2:1 %d:%d:0 %d", f.typeID, f.typeID, address, exported)
}

func run() error {
	types := []factory{
		typed(named(123)), typed("text"), typed([2]byte{'x', 'y'}), typed(cell{42, "ok"}),
		typed([]int{1, 2}), typed(map[string]int{"x": 1}), typed(struct{}{}), typed(new(int)),
	}
	interfaceType := reflect.TypeFor[methods]()
	visible, vok := interfaceType.MethodByName("Visible")
	hidden, hok := interfaceType.MethodByName("hidden")
	if !vok || !hok || !visible.IsExported() || hidden.IsExported() ||
		visible.PkgPath != "" || hidden.PkgPath != interfaceType.PkgPath() {
		return fmt.Errorf("actual interface methods disagree with PkgPath convention")
	}
	methods := []reflect.Method{{}, visible, hidden, {Name: "lower"}, {Name: "Upper", PkgPath: "example/pkg"}, {PkgPath: "\x00"}}
	var fixtures []fixture
	for id := -1; id < len(types); id++ {
		for _, method := range methods {
			fixtures = append(fixtures, fixture{id, false, method}, fixture{id, true, method})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			method := methods[random.IntN(len(methods))]
			if random.IntN(2) == 0 {
				method.Index = random.IntN(100)
				method.Name = fmt.Sprintf("method%d", random.IntN(100))
			}
			fixtures = append(fixtures, fixture{random.IntN(len(types)+1) - 1, random.IntN(2) == 0, method})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		address := 1
		if f.atNil {
			address = 0
		}
		fmt.Fprintf(&input, "%d %d", f.typeID, address)
		for _, b := range []byte(f.method.PkgPath) {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-reflect-new-method", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		if want := observe(f, types); got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	fmt.Printf("%d deterministic reflection fixtures matched across three declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
