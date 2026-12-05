package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type capArray [4]byte
type capChannel chan byte

func outcome(v reflect.Value) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			switch failure := caught.(type) {
			case *reflect.ValueError:
				out = fmt.Sprintf("!%s:%d", failure.Method, failure.Kind)
			case string:
				out = "!" + failure
			default:
				panic(caught)
			}
		}
	}()
	return strconv.Itoa(reflect.GoLeanCapNonSlice(v))
}

func TestGoLeanCapNonSlice(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_CAP_NON_SLICE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(v reflect.Value, length, capacity, arrayPointer int, want string) {
		t.Helper()
		got := outcome(v)
		if got != want {
			t.Fatalf("kind %v: got %q, want %q", v.Kind(), got, want)
		}
		fmt.Fprintf(rows, "%d %d %d %d|%s\n", v.Kind(), length, capacity, arrayPointer, got)
	}
	for capacity := range 9 {
		for occupancy := 0; occupancy <= capacity; occupancy++ {
			for _, closed := range []bool{false, true} {
				ch := make(chan byte, capacity)
				for i := 0; i < occupancy; i++ {
					ch <- byte(i)
				}
				if closed {
					close(ch)
				}
				for _, input := range []any{ch, (chan<- byte)(ch), (<-chan byte)(ch), capChannel(ch)} {
					emit(reflect.ValueOf(input), len(ch), cap(ch), 0, strconv.Itoa(cap(ch)))
				}
			}
		}
	}
	var nilChannel chan byte
	for _, input := range []any{nilChannel, (chan<- byte)(nilChannel), (<-chan byte)(nilChannel), capChannel(nilChannel)} {
		emit(reflect.ValueOf(input), 0, 0, 0, "0")
	}
	ch := make(chan byte, 5)
	hidden := reflect.ValueOf(struct{ channel chan byte }{ch}).Field(0)
	emit(hidden, len(ch), cap(ch), 0, "5")

	for _, length := range []int{0, 1, 3, 7, 32} {
		arr := reflect.ArrayOf(length, reflect.TypeFor[byte]())
		ptr := reflect.New(arr)
		want := strconv.Itoa(length)
		emit(ptr.Elem(), length, length, 0, want)
		emit(ptr, length, length, 1, want)
		emit(reflect.Zero(ptr.Type()), length, length, 1, want)
	}
	var array capArray
	emit(reflect.ValueOf(array), len(array), cap(array), 0, "4")
	emit(reflect.ValueOf(&array), len(array), cap(array), 1, "4")
	emit(reflect.ValueOf((*capArray)(nil)), len(array), cap(array), 1, "4")

	for _, ptr := range []any{(*int)(nil), new(int), new([]byte)} {
		emit(reflect.ValueOf(ptr), 0, 0, 0, "!reflect: call of reflect.Value.Cap on ptr to non-array Value")
	}
	for _, v := range []reflect.Value{
		{}, reflect.ValueOf(true), reflect.ValueOf(1), reflect.ValueOf(""), reflect.ValueOf(([]int)(nil)),
		reflect.ValueOf(make([]int, 2, 4)), reflect.ValueOf(map[int]int{1: 2}), reflect.ValueOf(func() {}),
		reflect.ValueOf(struct{}{}), reflect.ValueOf(new(any)).Elem(),
	} {
		emit(v, 0, 0, 0, fmt.Sprintf("!reflect.Value.Cap:%d", v.Kind()))
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
