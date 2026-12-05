package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedInt int
type namedString string
type namedMap map[int]string
type namedArray [2]int
type namedPointer *namedArray
type namedBool bool
type namedYield func(int) bool
type namedSeq func(namedYield)

func validFunction(typ reflect.Type) bool {
	if typ.IsVariadic() || typ.NumIn() != 1 || typ.NumOut() != 0 {
		return false
	}
	yield := typ.In(0)
	return yield.Kind() == reflect.Func && !yield.IsVariadic() && yield.NumIn() == 1 &&
		yield.NumOut() == 1 && yield.Out(0) == reflect.TypeFor[bool]()
}

func expectedCanSeq(typ reflect.Type) bool {
	kind := typ.Kind()
	if reflect.Int <= kind && kind <= reflect.Uintptr {
		return true
	}
	switch kind {
	case reflect.Array, reflect.Slice, reflect.Chan, reflect.Map, reflect.String:
		return true
	case reflect.Pointer:
		return typ.Elem().Kind() == reflect.Array
	case reflect.Func:
		return validFunction(typ)
	default:
		return false
	}
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func profile(typ reflect.Type) [11]int {
	fields := [11]int{int(typ.Kind())}
	switch typ.Kind() {
	case reflect.Pointer:
		fields[1] = flag(typ.Elem().Kind() == reflect.Array)
	case reflect.Chan:
		fields[2] = flag(typ.ChanDir() == reflect.SendDir)
	case reflect.Func:
		fields[3], fields[4], fields[5] = typ.NumIn(), typ.NumOut(), flag(typ.IsVariadic())
		if typ.NumIn() > 0 && typ.In(0).Kind() == reflect.Func {
			yield := typ.In(0)
			fields[6], fields[7], fields[8], fields[9] = 1, yield.NumIn(), yield.NumOut(), flag(yield.IsVariadic())
			if yield.NumOut() != 0 {
				fields[10] = flag(yield.Out(0).Kind() == reflect.Bool && yield.Out(0).PkgPath() == "")
			}
		}
	}
	return fields
}

func sendOnlyControl() (panicText string, calls int, err error) {
	channel := make(chan int, 1)
	channel <- 4
	close(channel)
	var sendOnly chan<- int = channel
	value := reflect.ValueOf(sendOnly)
	if !value.Type().CanSeq() {
		return "", 0, fmt.Errorf("pinned capability for send-only channel changed")
	}
	sequence := value.Seq()
	defer func() {
		if caught := recover(); caught != nil {
			panicText = fmt.Sprint(caught)
		}
	}()
	sequence(func(reflect.Value) bool { calls++; return false })
	return "", calls, nil
}

func run() error {
	panicText, calls, err := sendOnlyControl()
	if err != nil {
		return err
	}
	if panicText != "reflect: recv on send-only channel" || calls != 0 {
		return fmt.Errorf("send-only traversal returned %q and called yield %d times", panicText, calls)
	}
	types := []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](),
		reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](),
		reflect.TypeFor[uint](), reflect.TypeFor[uint8](), reflect.TypeFor[uint16](),
		reflect.TypeFor[uint32](), reflect.TypeFor[uint64](), reflect.TypeFor[uintptr](),
		reflect.TypeFor[float32](), reflect.TypeFor[float64](), reflect.TypeFor[complex64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[any](), reflect.TypeFor[struct{}](),
		reflect.TypeFor[namedInt](), reflect.TypeFor[namedString](), reflect.TypeFor[namedMap](),
		reflect.TypeFor[namedArray](), reflect.TypeFor[namedPointer](), reflect.TypeFor[namedSeq](),
		reflect.TypeFor[func()](), reflect.TypeFor[func(func(...int) bool)](),
		reflect.TypeFor[func(...func(int) bool)](), reflect.TypeFor[func(int)](),
	}
	for _, base := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[namedInt](), reflect.TypeFor[struct{}]()} {
		types = append(types, reflect.MapOf(reflect.TypeFor[int](), base), reflect.SliceOf(base),
			reflect.PointerTo(base))
		for _, direction := range []reflect.ChanDir{reflect.BothDir, reflect.RecvDir, reflect.SendDir} {
			types = append(types, reflect.ChanOf(direction, base))
		}
		for _, size := range []int{0, 1, 7} {
			array := reflect.ArrayOf(size, base)
			types = append(types, array, reflect.PointerTo(array), reflect.PointerTo(reflect.PointerTo(array)))
		}
	}
	integer, boolean := reflect.TypeFor[int](), reflect.TypeFor[bool]()
	for n := range 4 {
		inputs := make([]reflect.Type, n)
		for i := range inputs {
			inputs[i] = integer
		}
		for _, outputs := range [][]reflect.Type{nil, {boolean}, {reflect.TypeFor[namedBool]()}, {integer}, {boolean, boolean}} {
			callback := reflect.FuncOf(inputs, outputs, false)
			types = append(types, reflect.FuncOf([]reflect.Type{callback}, nil, false),
				reflect.FuncOf([]reflect.Type{callback, integer}, nil, false),
				reflect.FuncOf([]reflect.Type{callback}, []reflect.Type{boolean}, false))
		}
	}
	var input strings.Builder
	var wants []string
	for _, typ := range types {
		got, want := typ.CanSeq(), expectedCanSeq(typ)
		if got != want {
			return fmt.Errorf("CanSeq(%v) returned %t, want %t", typ, got, want)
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
	for i, got := range check.LeanRows("godiff-reflect-type-can-seq", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("type %v: Lean returned %q, want %q", types[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.CanSeq descriptors and the Go send-only traversal control passed.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
