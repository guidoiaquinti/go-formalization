package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type resultBool bool
type aliasBool = bool
type namedCallback func(int) aliasBool
type namedPairCallback func(string, int) bool
type namedSeq func(namedCallback)
type namedSeq2 func(namedPairCallback)
type badResultSeq func(func(int) resultBool)

func rangeFuncFlag(selected bool) int {
	if selected {
		return 1
	}
	return 0
}

func rangeFuncOracle(t reflect.Type, arity int) bool {
	if t.Kind() != reflect.Func || t.IsVariadic() || t.NumOut() != 0 || t.NumIn() != 1 {
		return false
	}
	fn := t.In(0)
	return fn.Kind() == reflect.Func && !fn.IsVariadic() && fn.NumIn() == arity &&
		fn.NumOut() == 1 && fn.Out(0) == reflect.TypeFor[bool]()
}

func rangeFuncProjection(t reflect.Type, arity int) [10]int {
	wire := [10]int{arity}
	if t.Kind() != reflect.Func {
		return wire
	}
	wire[1], wire[2], wire[3], wire[4] = 1, t.NumIn(), t.NumOut(), rangeFuncFlag(t.IsVariadic())
	if t.NumIn() == 0 {
		return wire
	}
	callback := t.In(0)
	if callback.Kind() != reflect.Func {
		return wire
	}
	wire[5], wire[6], wire[7], wire[8] = 1, callback.NumIn(), callback.NumOut(), rangeFuncFlag(callback.IsVariadic())
	if callback.NumOut() != 0 {
		wire[9] = rangeFuncFlag(callback.Out(0).Kind() == reflect.Bool && callback.Out(0).PkgPath() == "")
	}
	return wire
}

func TestGoLeanCanRangeFunc(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_CAN_RANGE_FUNC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(typ reflect.Type) {
		t.Helper()
		for _, arity := range []int{0, 1, 2, 3, 4, 5, 65535} {
			want := rangeFuncOracle(typ, arity)
			got := reflect.GoLeanCanRangeFunc(typ, uint16(arity))
			if got != want {
				t.Fatalf("%v arity %d: exact helper = %t, oracle = %t", typ, arity, got, want)
			}
			for i, number := range rangeFuncProjection(typ, arity) {
				if i != 0 {
					fmt.Fprint(rows, " ")
				}
				fmt.Fprint(rows, number)
			}
			fmt.Fprintf(rows, "|%t\n", got)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[struct{}](), reflect.TypeFor[any](),
		reflect.TypeFor[func()](), reflect.TypeFor[namedSeq](), reflect.TypeFor[namedSeq2](),
		reflect.TypeFor[badResultSeq](), reflect.TypeFor[func(...func(int) bool)](),
	} {
		emit(typ)
	}
	integer := reflect.TypeFor[int]()
	boolean := reflect.TypeFor[bool]()
	definedBool := reflect.TypeFor[resultBool]()
	for nInputs := range 5 {
		for _, outputs := range [][]reflect.Type{
			nil, {boolean}, {definedBool}, {integer}, {boolean, boolean}, {definedBool, boolean},
		} {
			for _, variadic := range []bool{false, true} {
				if nInputs == 0 && variadic {
					continue
				}
				inputs := make([]reflect.Type, nInputs)
				for i := range inputs {
					inputs[i] = integer
				}
				if variadic {
					inputs[nInputs-1] = reflect.SliceOf(integer)
				}
				callback := reflect.FuncOf(inputs, outputs, variadic)
				emit(reflect.FuncOf([]reflect.Type{callback}, nil, false))
				emit(reflect.FuncOf([]reflect.Type{callback, integer}, nil, false))
				emit(reflect.FuncOf([]reflect.Type{callback}, []reflect.Type{boolean}, false))
			}
		}
	}
	for _, bad := range []reflect.Type{integer, reflect.PointerTo(reflect.TypeFor[namedCallback]()), reflect.SliceOf(reflect.TypeFor[namedCallback]())} {
		emit(reflect.FuncOf([]reflect.Type{bad}, nil, false))
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
