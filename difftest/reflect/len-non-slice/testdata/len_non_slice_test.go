package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type lengthArray [4]byte
type lengthChannel chan byte
type lengthMap map[int]int
type lengthText string

func lengthOutcome(v reflect.Value) (out string) {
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
	return strconv.Itoa(reflect.GoLeanLenNonSlice(v))
}

func TestGoLeanLenNonSlice(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_LEN_NON_SLICE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(v reflect.Value, want string, profile ...int) {
		t.Helper()
		got := lengthOutcome(v)
		if got != want {
			t.Fatalf("kind %v: got %q, want %q", v.Kind(), got, want)
		}
		fmt.Fprint(rows, int(v.Kind()))
		for _, x := range profile {
			fmt.Fprintf(rows, " %d", x)
		}
		fmt.Fprintf(rows, "|%s\n", got)
	}
	for capacity := range 9 {
		for queued := 0; queued <= capacity; queued++ {
			for _, closed := range []bool{false, true} {
				ch := make(chan byte, capacity)
				for i := 0; i < queued; i++ {
					ch <- byte(i)
				}
				if closed {
					close(ch)
				}
				for _, input := range []any{ch, (chan<- byte)(ch), (<-chan byte)(ch), lengthChannel(ch)} {
					emit(reflect.ValueOf(input), strconv.Itoa(len(ch)), len(ch), cap(ch))
				}
			}
		}
	}
	var nilChannel chan byte
	for _, input := range []any{nilChannel, (chan<- byte)(nilChannel), (<-chan byte)(nilChannel), lengthChannel(nilChannel)} {
		emit(reflect.ValueOf(input), "0", 0, 0)
	}

	for _, length := range []int{0, 1, 3, 7, 32} {
		arr := reflect.ArrayOf(length, reflect.TypeFor[byte]())
		ptr := reflect.New(arr)
		want := strconv.Itoa(length)
		emit(ptr.Elem(), want, length)
		emit(ptr, want, length)
		emit(reflect.Zero(ptr.Type()), want, length)
	}
	var array lengthArray
	emit(reflect.ValueOf(array), "4", len(array))
	emit(reflect.ValueOf(&array), "4", len(array))
	emit(reflect.ValueOf((*lengthArray)(nil)), "4", len(array))

	emit(reflect.ValueOf(map[int]int(nil)), "0", 0)
	emit(reflect.ValueOf(lengthMap(nil)), "0", 0)
	m := make(map[int]int)
	for i := range 9 {
		m[i] = i
		m[i]++
		if i >= 3 && i%2 == 0 {
			delete(m, i-3)
		}
		for _, input := range []any{m, lengthMap(m)} {
			emit(reflect.ValueOf(input), strconv.Itoa(len(m)), len(m))
		}
	}

	for _, value := range []string{"", "A", "é日🙂x", "\x00\xffz", "\xe2\x82", "\xed\xa0\x80", "a\xf4\x8f\xbf\xbf"} {
		bytes := make([]int, len(value))
		for i := range len(value) {
			bytes[i] = int(value[i])
		}
		emit(reflect.ValueOf(value), strconv.Itoa(len(value)), bytes...)
		emit(reflect.ValueOf(lengthText(value)), strconv.Itoa(len(value)), bytes...)
	}
	hidden := reflect.ValueOf(struct{ text string }{"é"}).Field(0)
	emit(hidden, "2", 195, 169)

	for _, ptr := range []any{(*int)(nil), new(int), new([]byte)} {
		emit(reflect.ValueOf(ptr), "!reflect: call of reflect.Value.Len on ptr to non-array Value")
	}
	for _, v := range []reflect.Value{
		{}, reflect.ValueOf(true), reflect.ValueOf(1), reflect.ValueOf(([]int)(nil)),
		reflect.ValueOf(make([]int, 2, 4)), reflect.ValueOf(func() {}),
		reflect.ValueOf(struct{}{}), reflect.ValueOf(new(any)).Elem(),
	} {
		emit(v, fmt.Sprintf("!reflect.Value.Len:%d", v.Kind()))
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
