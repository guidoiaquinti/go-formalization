package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"os"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type leanDefaultByte uint8

func TestGoLeanMakeDefaultArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MAKE_DEFAULT_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Index    int
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	var dynamic any = false
	pointee := 11
	inputs := []reflect.Value{
		reflect.ValueOf(true),
		reflect.ValueOf(int(-7)), reflect.ValueOf(int8(-7)), reflect.ValueOf(int16(-7)),
		reflect.ValueOf(int32(-7)), reflect.ValueOf(int64(-7)),
		reflect.ValueOf(uint(7)), reflect.ValueOf(uint8(7)), reflect.ValueOf(uint16(7)),
		reflect.ValueOf(uint32(7)), reflect.ValueOf(uint64(7)), reflect.ValueOf(uintptr(7)),
		reflect.ValueOf(float32(1.25)), reflect.ValueOf(float64(1.25)),
		reflect.ValueOf(complex64(1 + 2i)), reflect.ValueOf(complex128(1 + 2i)),
		reflect.ValueOf([1]int{5}), reflect.Zero(reflect.TypeFor[chan int]()),
		reflect.Zero(reflect.TypeFor[func()]()), reflect.ValueOf(&dynamic).Elem(),
		reflect.ValueOf(map[string]bool{"key": true}), reflect.ValueOf(&pointee),
		reflect.ValueOf([]int{5}), reflect.ValueOf("plain"),
		reflect.ValueOf(struct{ Field bool }{true}), reflect.Zero(reflect.TypeFor[unsafe.Pointer]()),
		reflect.ValueOf([]byte{5}), reflect.ValueOf([1]byte{5}),
		reflect.ValueOf([]leanDefaultByte{5}), reflect.ValueOf([1]leanDefaultByte{5}),
	}
	if len(rows) != len(inputs) {
		t.Fatalf("got %d cases, want %d", len(rows), len(inputs))
	}
	for i, row := range rows {
		input := inputs[i]
		if row.Index != i+1 || (row.Index <= int(reflect.UnsafePointer) && reflect.Kind(row.Index) != input.Kind()) {
			t.Fatalf("fixture %d: index %d, kind %s", i, row.Index, input.Kind())
		}
		typ := input.Type()
		arshaler := makeDefaultArshaler(typ)
		if arshaler.marshal == nil || arshaler.unmarshal == nil {
			t.Fatalf("%s: missing arshaler functions", typ)
		}
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		addressable := reflect.New(typ).Elem()
		addressable.Set(input)
		err := arshaler.marshal(enc, addressableValue{addressable, false}, enc.Options().(*jsonopts.Struct))
		got := strings.TrimSuffix(out.String(), "\n")
		if err != nil {
			se, ok := err.(*SemanticError)
			if !ok || se.GoType != typ || out.Len() != 0 {
				t.Fatalf("%s: output %q, error %v", typ, out.String(), err)
			}
			got = "invalid"
		}
		if got != row.Expected {
			t.Fatalf("%s: got %q, want %q", typ, got, row.Expected)
		}
	}
	t.Logf("%d makeDefaultArshaler cases passed", len(rows))
}
