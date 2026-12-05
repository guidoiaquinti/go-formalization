package template

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
	"unsafe"
)

func TestGoLeanTruthValue(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_TRUTH_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	rows := bufio.NewWriter(out)
	check := func(value reflect.Value, tag string, observation int, want bool) {
		t.Helper()
		if got, ok := isTrue(value); got != want || !ok {
			t.Fatalf("private %s %s %d: got (%t,%t), want (%t,true)", value.Kind(), tag, observation, got, ok, want)
		}
		var dynamic any
		if value.IsValid() {
			dynamic = value.Interface()
		}
		// The three explicit interface-valued fixtures below contain nil,
		// false, or a typed nil pointer. All have a false dynamic value.
		dynamicWant := want && tag != "interface"
		if got, ok := IsTrue(dynamic); got != dynamicWant || !ok {
			t.Fatalf("public %s %s %d: got (%t,%t), want (%t,true)", value.Kind(), tag, observation, got, ok, dynamicWant)
		}
		if _, err := fmt.Fprintf(rows, "%s %d %t %t\n", tag, observation, want, dynamicWant); err != nil {
			t.Fatal(err)
		}
	}
	truthBit := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	check(reflect.Value{}, "invalid", 0, false)
	check(reflect.ValueOf(struct{}{}), "struct", 0, true)
	check(reflect.ValueOf([0]int{}), "length", 0, false)
	check(reflect.ValueOf([1]int{}), "length", 1, true)

	var nothing any
	check(reflect.ValueOf(&nothing).Elem(), "interface", 1, false)
	var zero any = false
	check(reflect.ValueOf(&zero).Elem(), "interface", 2, true)
	var typedNil any = (*int)(nil)
	check(reflect.ValueOf(&typedNil).Elem(), "interface", 3, true)

	sample := func(word uint64) {
		check(reflect.ValueOf(word&1 != 0), "bool", int(word&1), word&1 != 0)
		for _, item := range []struct {
			value   any
			nonzero bool
		}{
			{int(word), uint(word) != 0},
			{int8(word), word&0xff != 0},
			{int16(word), word&0xffff != 0},
			{int32(word), word&0xffffffff != 0},
			{int64(word), word != 0},
			{uint(word), uint(word) != 0},
			{uint8(word), word&0xff != 0},
			{uint16(word), word&0xffff != 0},
			{uint32(word), word&0xffffffff != 0},
			{word, word != 0},
			{uintptr(word), uintptr(word) != 0},
		} {
			check(reflect.ValueOf(item.value), "number", truthBit(item.nonzero), item.nonzero)
		}
		float32Value := math.Float32frombits(uint32(word))
		float64Value := math.Float64frombits(word)
		float32Nonzero := word&0x7fffffff != 0
		float64Nonzero := word&0x7fffffffffffffff != 0
		check(reflect.ValueOf(float32Value), "number", truthBit(float32Nonzero), float32Nonzero)
		check(reflect.ValueOf(float64Value), "number", truthBit(float64Nonzero), float64Nonzero)
		imaginary32 := math.Float32frombits(uint32(word >> 32))
		imaginary64 := math.Float64frombits(word << 32)
		complex32Nonzero := float32Nonzero || word>>32&0x7fffffff != 0
		complex64Nonzero := float64Nonzero || word<<32&0x7fffffffffffffff != 0
		check(reflect.ValueOf(complex(float32Value, imaginary32)), "number", truthBit(complex32Nonzero), complex32Nonzero)
		check(reflect.ValueOf(complex(float64Value, imaginary64)), "number", truthBit(complex64Nonzero), complex64Nonzero)

		length := int(word & 7)
		check(reflect.ValueOf(string(make([]byte, length))), "length", length, length > 0)
		check(reflect.ValueOf(make([]byte, length)), "length", length, length > 0)
		entries := make(map[int]int, length)
		for i := range length {
			entries[i] = 0
		}
		check(reflect.ValueOf(entries), "length", length, length > 0)
	}
	check(reflect.ValueOf([]byte(nil)), "length", 0, false)
	check(reflect.ValueOf(map[int]int(nil)), "length", 0, false)
	number := 0
	for _, item := range []struct {
		nilValue     any
		presentValue any
	}{
		{(chan int)(nil), make(chan int)},
		{(func())(nil), func() {}},
		{(*int)(nil), &number},
		{unsafe.Pointer(nil), unsafe.Pointer(&number)},
	} {
		check(reflect.ValueOf(item.nilValue), "nilable", 1, false)
		check(reflect.ValueOf(item.presentValue), "nilable", 0, true)
	}
	for _, word := range []uint64{
		0, 1, 0x80000000, 0x8000000000000000, 0x8000000080000000,
		0x7f800000, 0xff800000, 0x7f800001, 0x7ff0000000000000,
		0xfff0000000000000, 0x7ff8000000000001, 0x100000000, ^uint64(0),
	} {
		sample(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 2000 {
			sample(random.Uint64())
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
