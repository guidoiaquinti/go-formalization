package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sequenceByte byte
type sequenceArray [3]sequenceByte
type sequenceSlice []sequenceByte
type sequenceText string
type sequenceHidden[T any] struct{ value T }

func sequenceWrap[T any](value T, route int) (reflect.Value, func() T) {
	switch route {
	case 0:
		return reflect.ValueOf(value), func() T { return value }
	case 1:
		return reflect.ValueOf(&value).Elem(), func() T { return value }
	default:
		h := &sequenceHidden[T]{value}
		return reflect.ValueOf(h).Elem().Field(0), func() T { return h.value }
	}
}

type seqFixture struct {
	value                                   reflect.Value
	kind, length, cap, nil, arrayPtr, named int
	data                                    []byte
	backing                                 func(int) byte
}

func makeFixture(shape, variant, route int) seqFixture {
	f := seqFixture{}
	switch shape {
	case 0:
	case 1:
		f.value, _ = sequenceWrap(true, route)
		f.kind = 1
	case 2, 10:
		f.kind, f.length, f.cap = 17, 3, 3
		array := [3]sequenceByte{sequenceByte(variant), 195, 255}
		f.data = []byte{byte(array[0]), byte(array[1]), byte(array[2])}
		if shape == 2 {
			var current func() [3]sequenceByte
			f.value, current = sequenceWrap(array, route)
			f.backing = func(i int) byte { return byte(current()[i]) }
		} else {
			var current func() sequenceArray
			f.value, current = sequenceWrap(sequenceArray(array), route)
			f.backing = func(i int) byte { return byte(current()[i]) }
		}
	case 3, 4:
		f.kind = 23
		f.length = [4]int{0, 0, 2, 4}[variant]
		f.cap = [4]int{0, 3, 5, 4}[variant]
		var data []sequenceByte
		if variant == 0 {
			f.nil = 1
		} else {
			data = make([]sequenceByte, f.cap)
			for i := range data {
				data[i] = sequenceByte(250 + i%4)
			}
		}
		for _, b := range data {
			f.data = append(f.data, byte(b))
		}
		f.backing = func(i int) byte { return byte(data[i]) }
		if shape == 4 {
			f.value, _ = sequenceWrap(sequenceSlice(data[:f.length]), route)
			f.named = 1
		} else {
			f.value, _ = sequenceWrap(data[:f.length], route)
		}
	case 5:
		f.kind = 24
		f.length = [4]int{0, 1, 3, 5}[variant]
		f.data = []byte{0, 195, 169, 255, 1}[:f.length]
		f.value, _ = sequenceWrap(sequenceText(f.data), route)
	case 6:
		f.kind = 18
		f.length, f.cap = variant, variant*2
		var ch chan int
		if variant != 0 {
			ch = make(chan int, f.cap)
			for range f.length {
				ch <- 1
			}
		}
		f.value, _ = sequenceWrap(ch, route)
	case 7:
		f.kind, f.length = 21, variant
		var m map[int]int
		if variant != 0 {
			m = make(map[int]int)
			for i := range f.length {
				m[i] = i
			}
		}
		f.value, _ = sequenceWrap(m, route)
	case 8:
		f.kind, f.length, f.cap, f.arrayPtr = 22, 3, 3, 1
		var p *[3]sequenceByte
		if variant%2 == 1 {
			p = new([3]sequenceByte)
		}
		f.value, _ = sequenceWrap(p, route)
	case 9:
		f.kind = 22
		var p *int
		if variant%2 == 1 {
			p = new(int)
		}
		f.value, _ = sequenceWrap(p, route)
	}
	return f
}

func sequenceCapture(method string, kind int, run func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.Value."+method || int(p.Kind) != kind {
				panic(p)
			}
			result = fmt.Sprintf("!kind%d", kind)
		case string:
			switch p {
			case "reflect: call of reflect.Value.Len on ptr to non-array Value",
				"reflect: call of reflect.Value.Cap on ptr to non-array Value":
				result = "!ptr"
			case "reflect: array index out of range":
				result = "!array-bounds"
			case "reflect: slice index out of range", "reflect.Value.Slice: slice index out of bounds",
				"reflect.Value.Slice3: slice index out of bounds":
				result = "!slice-bounds"
			case "reflect: string index out of range", "reflect.Value.Slice: string slice index out of bounds":
				result = "!string-bounds"
			case "reflect.Value.Slice: slice of unaddressable array", "reflect.Value.Slice3: slice of unaddressable array":
				result = "!unaddressable"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return run()
}

func assertSequenceAlias(v reflect.Value, backing func(int) byte, i int) {
	if v.CanSet() {
		old := v.Uint()
		v.SetUint(old ^ 0xff)
		if got := backing(i); got != byte(old^0xff) {
			panic("element does not alias the original storage")
		}
		v.SetUint(old)
	}
}

func windowSequence(v reflect.Value, f seqFixture, i int) string {
	var values []string
	var capacity int
	isNil := false
	identity := "text"
	if v.Kind() == reflect.String {
		if v.Type() != reflect.TypeFor[sequenceText]() {
			panic("string slicing changed its defined identity")
		}
		capacity = v.Len()
		for _, b := range []byte(v.String()) {
			values = append(values, strconv.Itoa(int(b)))
		}
	} else {
		identity = "slice"
		if f.named == 1 {
			if v.Type() != reflect.TypeFor[sequenceSlice]() {
				panic("slice changed its defined identity")
			}
			identity = "named"
		} else if v.Type() != reflect.TypeFor[[]sequenceByte]() {
			panic("array or slice returned the wrong slice identity")
		}
		capacity, isNil = v.Cap(), v.IsNil()
		for j := range v.Len() {
			x := v.Index(j)
			values = append(values, strconv.FormatUint(x.Uint(), 10))
			assertSequenceAlias(x, f.backing, i+j)
		}
	}
	return fmt.Sprintf("%d:%d:%t:%t:%t:%t:%s:%s", v.Len(), capacity, v.CanAddr(), v.CanSet(), v.CanInterface(), isNil, identity,
		strings.Join(values, "."))
}

func observeSequence(f seqFixture, i, j, k int) string {
	v := f.value
	if int(v.Kind()) != f.kind {
		panic("wrong sequence fixture kind")
	}
	return strings.Join([]string{
		sequenceCapture("Len", f.kind, func() string { return strconv.Itoa(v.Len()) }),
		sequenceCapture("Cap", f.kind, func() string { return strconv.Itoa(v.Cap()) }),
		sequenceCapture("Index", f.kind, func() string {
			x := v.Index(i)
			defined := x.Type() == reflect.TypeFor[sequenceByte]()
			if !defined && x.Type() != reflect.TypeFor[byte]() {
				panic("Index yielded the wrong element descriptor")
			}
			assertSequenceAlias(x, f.backing, i)
			return fmt.Sprintf("%d:%t:%t:%t:%t", x.Uint(), x.CanAddr(), x.CanSet(), x.CanInterface(), defined)
		}),
		sequenceCapture("Slice", f.kind, func() string { return windowSequence(v.Slice(i, j), f, i) }),
		sequenceCapture("Slice3", f.kind, func() string { return windowSequence(v.Slice3(i, j, k), f, i) }),
	}, "|")
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	for shape := range 11 {
		for variant := range 4 {
			for route := range 3 {
				f := makeFixture(shape, variant, route)
				for i := -1; i <= 5; i++ {
					for j := -1; j <= 5; j++ {
						for k := -1; k <= 5; k++ {
							var row strings.Builder
							fmt.Fprintf(&row, "%d %d %d %d %d %d %d %d %d %d", f.kind, f.length, f.cap, route, f.nil, f.arrayPtr, f.named, i, j, k)
							for _, b := range f.data {
								fmt.Fprintf(&row, " %d", b)
							}
							rows = append(rows, row.String())
							input.WriteString(row.String() + "\n")
							wants = append(wants, observeSequence(f, i, j, k))
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-sequence", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection sequence profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
