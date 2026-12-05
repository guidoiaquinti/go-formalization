package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedSlice []int
type namedMap map[string]int
type namedChan chan int

type fixture struct {
	typeID, length, capacity, buffer, hint, indirect int
}

var panicCodes = map[string]int{
	"reflect.MakeSlice of non-slice type":           1,
	"reflect.MakeSlice: negative len":               2,
	"reflect.MakeSlice: negative cap":               3,
	"reflect.MakeSlice: len > cap":                  4,
	"reflect.MakeChan of non-chan type":             5,
	"reflect.MakeChan: negative buffer size":        6,
	"reflect.MakeChan: unidirectional channel type": 7,
	"reflect.MakeMapWithSize of non-map type":       8,
}

func construction(typ reflect.Type, id int, makeValue func() reflect.Value) (result string) {
	var v reflect.Value
	func() {
		defer func() {
			if p := recover(); p != nil {
				code := panicCodes[fmt.Sprint(p)]
				if code == 0 {
					panic(p)
				}
				result = fmt.Sprintf("e%d", code)
			}
		}()
		v = makeValue()
	}()
	if result != "" {
		return result
	}
	if v.Type() != typ || v.IsNil() {
		panic("constructor returned the wrong type or a nil value")
	}
	capacity := 0
	if v.Kind() != reflect.Map {
		capacity = v.Cap()
	}
	if v.Kind() == reflect.Slice {
		for i := 0; i < v.Len(); i++ {
			if !v.Index(i).IsZero() {
				panic("new slice contains a nonzero element")
			}
		}
	}
	return fmt.Sprintf("%d:%d:%d", id, v.Len(), capacity)
}

func indirectResult(mode int) (int, error) {
	x := 21
	p := &x
	values := []reflect.Value{
		{}, reflect.ValueOf((*int)(nil)), reflect.ValueOf(p), reflect.ValueOf(&p),
		reflect.ValueOf(x), reflect.ValueOf(p).Elem(), reflect.ValueOf((*any)(nil)),
	}
	in := values[mode]
	got := reflect.Indirect(in)
	switch mode {
	case 0, 1, 6:
		if !got.IsValid() {
			return 0, nil
		}
	case 2:
		if got.IsValid() && got.CanSet() && got.Int() == 21 {
			got.SetInt(42)
			if x == 42 {
				return 2, nil
			}
		}
	case 3:
		if got == in.Elem() && got.Kind() == reflect.Pointer && got.Interface() == p {
			return 2, nil
		}
	default:
		if got == in {
			return 1, nil
		}
	}
	return 0, fmt.Errorf("unexpected Indirect result for mode %d", mode)
}

func run() error {
	types := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[[]byte](), reflect.TypeFor[namedSlice](),
		reflect.TypeFor[[]struct{}](), reflect.TypeFor[map[int]string](), reflect.TypeFor[namedMap](),
		reflect.TypeFor[chan string](), reflect.TypeFor[namedChan](),
		reflect.TypeFor[chan<- int](), reflect.TypeFor[<-chan int](), reflect.TypeFor[[2]int](),
	}
	bounds := []int{math.MinInt, -2, -1, 0, 1, 2, 8}
	var fixtures []fixture
	for id := range types {
		for i, length := range bounds {
			for j, capacity := range bounds {
				fixtures = append(fixtures, fixture{id, length, capacity, length, capacity, (i + j) % 7})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			fixtures = append(fixtures, fixture{random.IntN(len(types)), random.IntN(21) - 5,
				random.IntN(21) - 5, random.IntN(21) - 5, random.IntN(81) - 16, random.IntN(7)})
		}
	}
	var input strings.Builder
	for _, f := range fixtures {
		typ := types[f.typeID]
		direction := reflect.ChanDir(0)
		if typ.Kind() == reflect.Chan {
			direction = typ.ChanDir()
		}
		mode := f.indirect
		if mode == 6 {
			mode = 1
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", f.typeID, typ.Kind(), int(direction),
			f.length, f.capacity, f.buffer, f.hint, mode)
	}
	for i, got := range check.LeanRows("godiff-reflect-make-indirect", len(fixtures), strings.NewReader(input.String())) {
		f := fixtures[i]
		typ := types[f.typeID]
		s := construction(typ, f.typeID, func() reflect.Value { return reflect.MakeSlice(typ, f.length, f.capacity) })
		c := construction(typ, f.typeID, func() reflect.Value { return reflect.MakeChan(typ, f.buffer) })
		m := construction(typ, f.typeID, func() reflect.Value { return reflect.MakeMap(typ) })
		h := construction(typ, f.typeID, func() reflect.Value { return reflect.MakeMapWithSize(typ, f.hint) })
		v, err := indirectResult(f.indirect)
		if err != nil {
			return err
		}
		if want := fmt.Sprintf("%s %s %s %s %d", s, c, m, h, v); got != want {
			return fmt.Errorf("fixture %+v: Lean %q, Go %q", f, got, want)
		}
	}
	fmt.Printf("%d deterministic reflection fixtures matched across five declarations\n", len(fixtures))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
