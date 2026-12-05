package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sequenceText string
type sequenceMap map[string]int
type sequenceArray [3]int
type sequencePointer *sequenceArray
type resultBool bool
type pairCallback func(string, int) bool
type namedPairSeq func(pairCallback)

func functionAllowsPairs(t reflect.Type) bool {
	if t.IsVariadic() || t.NumIn() != 1 || t.NumOut() != 0 {
		return false
	}
	inner := t.In(0)
	return inner.Kind() == reflect.Func && inner.NumIn() == 2 && !inner.IsVariadic() &&
		inner.NumOut() == 1 && inner.Out(0) == reflect.TypeFor[bool]()
}

func expectedCanSeq2(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return true
	case reflect.Pointer:
		return t.Elem().Kind() == reflect.Array
	case reflect.Func:
		return functionAllowsPairs(t)
	}
	return false
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func profile(t reflect.Type) [11]int {
	p := [11]int{int(t.Kind())}
	switch t.Kind() {
	case reflect.Pointer:
		p[1] = flag(t.Elem().Kind() == reflect.Array)
	case reflect.Chan:
		p[2] = flag(t.ChanDir() == reflect.SendDir)
	case reflect.Func:
		p[3], p[4], p[5] = t.NumIn(), t.NumOut(), flag(t.IsVariadic())
		if t.NumIn() > 0 && t.In(0).Kind() == reflect.Func {
			yield := t.In(0)
			p[6], p[7], p[8], p[9] = 1, yield.NumIn(), yield.NumOut(), flag(yield.IsVariadic())
			if yield.NumOut() != 0 {
				p[10] = flag(yield.Out(0).Kind() == reflect.Bool && yield.Out(0).PkgPath() == "")
			}
		}
	}
	return p
}

func run() error {
	types := []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[float64](), reflect.TypeFor[complex128](),
		reflect.TypeFor[any](), reflect.TypeFor[struct{}](), reflect.TypeFor[int](),
		reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](),
		reflect.TypeFor[int64](), reflect.TypeFor[uint](), reflect.TypeFor[uint8](),
		reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64](),
		reflect.TypeFor[uintptr](), reflect.TypeFor[string](), reflect.TypeFor[sequenceText](),
		reflect.TypeFor[sequenceMap](), reflect.TypeFor[sequenceArray](), reflect.TypeFor[sequencePointer](),
		reflect.TypeFor[namedPairSeq](), reflect.TypeFor[func(...pairCallback)](),
		reflect.TypeFor[func(func(int, ...string) bool)](), reflect.TypeFor[func(func(int) bool)](),
	}
	for _, base := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[sequenceText](), reflect.TypeFor[struct{}]()} {
		types = append(types, reflect.MapOf(reflect.TypeFor[int](), base), reflect.SliceOf(base), reflect.PointerTo(base))
		for _, direction := range []reflect.ChanDir{reflect.BothDir, reflect.RecvDir, reflect.SendDir} {
			types = append(types, reflect.ChanOf(direction, base))
		}
		for _, length := range []int{0, 1, 7} {
			array := reflect.ArrayOf(length, base)
			types = append(types, array, reflect.PointerTo(array), reflect.PointerTo(reflect.PointerTo(array)))
		}
	}
	integer, boolean := reflect.TypeFor[int](), reflect.TypeFor[bool]()
	for n := range 4 {
		in := make([]reflect.Type, n)
		for i := range in {
			in[i] = integer
		}
		for _, out := range [][]reflect.Type{nil, {boolean}, {reflect.TypeFor[resultBool]()}, {integer}, {boolean, boolean}} {
			callback := reflect.FuncOf(in, out, false)
			types = append(types, reflect.FuncOf([]reflect.Type{callback}, nil, false),
				reflect.FuncOf([]reflect.Type{callback, integer}, nil, false),
				reflect.FuncOf([]reflect.Type{callback}, []reflect.Type{boolean}, false))
		}
	}
	var input strings.Builder
	var wants []string
	for _, typ := range types {
		got, want := typ.CanSeq2(), expectedCanSeq2(typ)
		if got != want {
			return fmt.Errorf("CanSeq2(%v) returned %t, want %t", typ, got, want)
		}
		for i, value := range profile(typ) {
			if i != 0 {
				input.WriteByte(' ')
			}
			input.WriteString(strconv.Itoa(value))
		}
		input.WriteByte('\n')
		wants = append(wants, strconv.FormatBool(got))
	}
	for i, got := range check.LeanRows("godiff-reflect-type-can-seq2", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("type %v: Lean returned %q, want %q", types[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.CanSeq2 descriptors.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
