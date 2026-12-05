package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
)

type bytesAlias = []byte
type namedBytes []byte
type 非関数 struct{ Bytes []byte }

func observed(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.FormatBool(t.IsVariadic())
}

func main() {
	boolType := reflect.TypeFor[bool]()
	outputs := make([]reflect.Type, 127)
	for i := range outputs {
		outputs[i] = boolType
	}
	args := []reflect.Type{reflect.TypeFor[[]byte]()}
	cases := []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[func(bytesAlias)](), "false"},
		{reflect.TypeFor[func(namedBytes)](), "false"},
		{reflect.TypeFor[func(...namedBytes)](), "true"},
		{reflect.TypeFor[func(...byte) bool](), "true"},
		{reflect.TypeFor[func() func(...byte)](), "false"},
		{reflect.TypeFor[func(fn func(...byte))](), "false"},
		{reflect.FuncOf(args, outputs, false), "false"},
		{reflect.FuncOf(args, outputs, true), "true"},
		{reflect.TypeFor[非関数](), "!reflect: IsVariadic of non-func type main.非関数"},
		{reflect.TypeFor[*func(...int)](), "!reflect: IsVariadic of non-func type *func(...int)"},
	}
	sliceFailures, resultFailures := 0, 0
	for _, c := range cases {
		if got := observed(c.typ); got != c.want {
			log.Fatalf("%v: actual %q, want %q", c.typ, got, c.want)
		}
		if c.typ.Kind() != reflect.Func {
			continue
		}
		lastInputSlice := c.typ.NumIn() != 0 && c.typ.In(c.typ.NumIn()-1).Kind() == reflect.Slice
		if strconv.FormatBool(lastInputSlice) != c.want {
			sliceFailures++
		}
		if strconv.FormatBool(c.typ.NumOut() != 0) != c.want {
			resultFailures++
		}
	}
	if sliceFailures != 3 || resultFailures != 3 {
		log.Fatalf("mutation counts: last input slice %d, nonzero result count %d", sliceFailures, resultFailures)
	}
	fmt.Printf("IsVariadic controls passed (%d cases), rejecting %d slice-tail and %d result-count substitutions.\n",
		len(cases), sliceFailures, resultFailures)
}
