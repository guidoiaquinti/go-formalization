package main

import (
	"fmt"
	"log"
	"reflect"
)

type namedArray [3]string
type namedPointer *namedArray
type namedBool bool
type namedCallback func(int, string) bool

type capability [2]bool

func pinned(t reflect.Type) capability {
	return capability{t.CanSeq(), t.CanSeq2()}
}

func oneWayChannels(t reflect.Type) capability {
	result := pinned(t)
	if t.Kind() == reflect.Chan && t.ChanDir() == reflect.SendDir {
		result[0] = false
	}
	return result
}

func swapFunctionArity(t reflect.Type) capability {
	result := pinned(t)
	if t.Kind() == reflect.Func {
		result[0], result[1] = result[1], result[0]
	}
	return result
}

func acceptAllPointers(t reflect.Type) capability {
	if t.Kind() == reflect.Pointer {
		return capability{true, true}
	}
	return pinned(t)
}

func acceptNamedBool(t reflect.Type) capability {
	if t.Kind() == reflect.Func && t.NumIn() == 1 {
		callback := t.In(0)
		if callback.Kind() == reflect.Func && callback.NumOut() == 1 &&
			callback.Out(0).Kind() == reflect.Bool && callback.Out(0) != reflect.TypeFor[bool]() {
			return capability{callback.NumIn() == 1, callback.NumIn() == 2}
		}
	}
	return pinned(t)
}

func acceptPairIntegers(t reflect.Type) capability {
	result := pinned(t)
	if t.Kind() == reflect.Uintptr {
		result[1] = true
	}
	return result
}

func main() {
	fixtures := []struct {
		typ  reflect.Type
		want capability
	}{
		{reflect.TypeFor[chan<- int](), capability{true, false}},
		{reflect.TypeFor[<-chan int](), capability{true, false}},
		{reflect.TypeFor[chan int](), capability{true, false}},
		{reflect.TypeFor[uintptr](), capability{true, false}},
		{reflect.TypeFor[map[int]string](), capability{true, true}},
		{reflect.TypeFor[namedPointer](), capability{true, true}},
		{reflect.TypeFor[*[]string](), capability{false, false}},
		{reflect.TypeFor[**namedArray](), capability{false, false}},
		{reflect.TypeFor[func(func(int) bool)](), capability{true, false}},
		{reflect.TypeFor[func(namedCallback)](), capability{false, true}},
		{reflect.TypeFor[func(func(int) namedBool)](), capability{false, false}},
		{reflect.TypeFor[func(func(int, string) namedBool)](), capability{false, false}},
		{reflect.TypeFor[func(func(int, ...string) bool)](), capability{false, false}},
	}
	for _, control := range []struct {
		name string
		run  func(reflect.Type) capability
		want [2]int
	}{
		{"pinned helpers", pinned, [2]int{0, 0}},
		{"reject send-only channels", oneWayChannels, [2]int{1, 0}},
		{"swap function arities", swapFunctionArity, [2]int{2, 2}},
		{"accept every pointer", acceptAllPointers, [2]int{2, 2}},
		{"accept a named bool result", acceptNamedBool, [2]int{1, 1}},
		{"accept uintptr for pairs", acceptPairIntegers, [2]int{0, 1}},
	} {
		var got [2]int
		for _, fixture := range fixtures {
			result := control.run(fixture.typ)
			for i, expected := range fixture.want {
				if result[i] != expected {
					got[i]++
				}
			}
		}
		if got != control.want {
			log.Fatalf("%s: mismatches = %v, want %v", control.name, got, control.want)
		}
		fmt.Printf("%s: CanSeq and CanSeq2 mismatches %v\n", control.name, got)
	}
}
