package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type definedBool bool

func boolGuardOutcome(call func()) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			failure, ok := caught.(*reflect.ValueError)
			if !ok {
				panic(caught)
			}
			out = fmt.Sprintf("!%s:%d", failure.Method, failure.Kind)
		}
	}()
	call()
	return "ok"
}

func TestGoLeanPanicNotBool(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_PANIC_NOT_BOOL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var iface any
	hidden := reflect.ValueOf(&struct {
		flag   bool
		number int
	}{true, 7}).Elem()
	values := []reflect.Value{{}, reflect.ValueOf(&iface).Elem(), hidden.Field(0), hidden.Field(1)}
	for _, value := range []any{
		false, true, definedBool(false), definedBool(true),
		int(0), int8(0), int16(0), int32(0), int64(0),
		uint(0), uint8(0), uint16(0), uint32(0), uint64(0), uintptr(0),
		float32(0), float64(0), complex64(0), complex128(0),
		[1]int{}, (chan int)(nil), (func())(nil), (map[int]int)(nil), (*int)(nil),
		([]int)(nil), "", struct{}{},
	} {
		values = append(values, reflect.ValueOf(value))
	}
	for _, v := range values {
		for route, call := range []struct {
			method string
			invoke func()
		}{
			{"unknown method", func() { reflect.GoLeanPanicNotBool(v) }},
			{"reflect.Value.GoLeanPanicNotBoolProbe", func() { v.GoLeanPanicNotBoolProbe() }},
			{"reflect.Value.Bool", func() { _ = v.Bool() }},
		} {
			want := "ok"
			if v.Kind() != reflect.Bool {
				want = fmt.Sprintf("!%s:%d", call.method, v.Kind())
			}
			got := boolGuardOutcome(call.invoke)
			if got != want {
				t.Fatalf("route %d, kind %s: got %q, want %q", route, v.Kind(), got, want)
			}
			fmt.Fprintf(rows, "%d %d|%s\n", v.Kind(), route, got)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
