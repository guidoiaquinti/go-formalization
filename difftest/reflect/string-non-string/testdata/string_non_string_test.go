package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type printable int
type typedText string
type 形 int
type genericShape[T any] struct{ value T }
type stringShape interface{ String() string }

var payloadCalls int

func (p printable) String() string {
	payloadCalls++
	return fmt.Sprintf("payload:%d", int(p))
}

func TestGoLeanStringNonString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_STRING_NON_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(v reflect.Value, descriptor string) {
		t.Helper()
		want := "<invalid Value>"
		if v.IsValid() {
			if actual := v.Type().String(); actual != descriptor {
				t.Fatalf("fixture type %q, want %q", actual, descriptor)
			}
			want = "<" + descriptor + " Value>"
			fmt.Fprint(rows, "1")
			for _, runeValue := range descriptor {
				fmt.Fprintf(rows, " %d", runeValue)
			}
		} else {
			fmt.Fprint(rows, "0")
		}
		if actual := reflect.GoLeanStringNonString(v); actual != want {
			t.Fatalf("descriptor %q: helper = %q, want %q", descriptor, actual, want)
		}
		fmt.Fprintf(rows, "|%s\n", want)
	}
	emit(reflect.Value{}, "")
	for _, value := range []int{-3, 0, 1, 7} {
		pointer := &value
		ch := make(chan int, 7)
		m := map[string]int{"x": value}
		arr := [2]int{1, value}
		var holder any = printable(value)
		var typed stringShape = printable(value)
		for _, fixture := range []struct {
			value      any
			descriptor string
		}{
			{value, "int"}, {uint(value), "uint"}, {value == 0, "bool"}, {float64(value), "float64"},
			{printable(value), "reflect_test.printable"}, {形(value), "reflect_test.形"},
			{pointer, "*int"}, {(*int)(nil), "*int"}, {arr, "[2]int"},
			{arr[:], "[]int"}, {[]int(nil), "[]int"}, {m, "map[string]int"}, {(map[string]int)(nil), "map[string]int"},
			{ch, "chan int"}, {(<-chan int)(ch), "<-chan int"}, {(chan<- int)(ch), "chan<- int"},
			{func(int) string { return "ignored" }, "func(int) string"}, {(func(int) string)(nil), "func(int) string"},
			{genericShape[map[string]int]{m}, "reflect_test.genericShape[map[string]int]"},
		} {
			emit(reflect.ValueOf(fixture.value), fixture.descriptor)
		}
		emit(reflect.ValueOf(&holder).Elem(), "interface {}")
		emit(reflect.ValueOf(&typed).Elem(), "reflect_test.stringShape")
	}
	for _, text := range []string{"", "x", "é日🙂", "\x00\xff\n"} {
		emit(reflect.ValueOf(text), "string")
		emit(reflect.ValueOf(typedText(text)), "reflect_test.typedText")
		if got := reflect.ValueOf(text).String(); got != text {
			t.Fatalf("public string fast path returned %q, want %q", got, text)
		}
	}
	hidden := reflect.ValueOf(struct{ text typedText }{"concealed"}).Field(0)
	emit(hidden, "reflect_test.typedText")
	if got := reflect.ValueOf(123).String(); got != "<int Value>" {
		t.Fatalf("public integer diagnostic = %q, want %q", got, "<int Value>")
	}
	if payloadCalls != 0 {
		t.Fatalf("called underlying String method %d times", payloadCalls)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
