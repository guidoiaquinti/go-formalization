package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type emitterComposite struct {
	A int64
	B *int64
	C int64
}
type emitterNamedInt int64

func compositeUint(v uint64) []byte {
	if v < 128 {
		return []byte{byte(v)}
	}
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], v)
	tail := bytes.TrimLeft(word[:], "\x00")
	return append([]byte{byte(-len(tail))}, tail...)
}
func compositeInt(v int64) []byte {
	if v < 0 {
		return compositeUint(uint64(-(v+1))*2 + 1)
	}
	return compositeUint(uint64(v) * 2)
}
func compositeFlag(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestGoLeanGobEncodeComposites(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_ENCODE_COMPOSITES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	intType := reflect.TypeFor[int64]()
	enc := NewEncoder(io.Discard)
	buffer := func() *encBuffer {
		b := new(encBuffer)
		b.Write([]byte{9})
		return b
	}
	check := func(got, want []byte) string {
		t.Helper()
		if !bytes.Equal(got, want) {
			t.Fatalf("encoded %x, want %x", got, want)
		}
		return fmt.Sprintf("%x", got)
	}
	emit := func(mode int, hasPtr, send bool, a, b, c int64, values []int64) {
		t.Helper()
		var outputs []string
		n := emitterNamedInt(a)
		var scalar reflect.Value
		switch mode {
		case 0:
			scalar = reflect.ValueOf(n)
		case 1:
			scalar = reflect.ValueOf(&n)
		case 2:
			scalar = reflect.ValueOf((*emitterNamedInt)(nil))
		}
		engine := getEncEngine(userType(scalar.Type()), nil)
		if mode != 0 {
			// The outer encoder normally dereferences its argument before
			// passing it to encodeSingle. Supply the direct helper with a copy
			// of the real operation configured for one level of indirection.
			instr := engine.instr[0]
			instr.indir = 1
			engine = &encEngine{instr: []encInstr{instr}}
		}
		singleBuffer := buffer()
		enc.encodeSingle(singleBuffer, engine, scalar)
		expected := []byte{9}
		if mode != 2 {
			expected = append(append(expected, 0), compositeInt(a)...)
		}
		outputs = append(outputs, check(singleBuffer.Bytes(), expected))
		source := emitterComposite{A: a, C: c}
		if hasPtr {
			source.B = &b
		}
		sv := reflect.ValueOf(source)
		structBuffer := buffer()
		enc.encodeStruct(structBuffer, getEncEngine(userType(sv.Type()), nil), sv)
		expected = []byte{9}
		last := -1
		for index, n := range []int64{a, b, c} {
			if n == 0 || index == 1 && !hasPtr {
				continue
			}
			expected = append(expected, compositeUint(uint64(index-last))...)
			expected = append(expected, compositeInt(n)...)
			last = index
		}
		outputs = append(outputs, check(structBuffer.Bytes(), append(expected, 0)))
		arrayBuffer := buffer()
		var arr reflect.Value
		var helper encHelper
		fastHandled := false
		indir := 0
		count := len(values)
		if mode == 0 {
			arr = reflect.New(reflect.ArrayOf(count, intType)).Elem()
			for i, n := range values {
				arr.Index(i).SetInt(n)
			}
			helper = func(state *encoderState, v reflect.Value) bool {
				fastHandled = encArrayHelper[reflect.Int64](state, v)
				return fastHandled
			}
		} else {
			ptrs := make([]*int64, 0, len(values)+1)
			for _, v := range values {
				ptrs = append(ptrs, new(v))
			}
			if mode == 2 {
				ptrs = append(ptrs, nil)
			}
			arr = reflect.ValueOf(ptrs)
			count, indir = len(ptrs), 1
		}
		var arrayErr error
		func() {
			defer catchError(&arrayErr)
			enc.encodeArray(arrayBuffer, arr, encInt, indir, count, helper)
		}()
		if mode == 0 && !fastHandled {
			t.Fatal("native int64 array helper did not handle the array")
		}
		if mode == 2 {
			if arrayErr == nil || arrayErr.Error() != "gob: encodeArray: nil element" {
				t.Fatalf("nil array element: %v", arrayErr)
			}
		} else if arrayErr != nil {
			t.Fatal(arrayErr)
		}
		expected = append([]byte{9}, compositeUint(uint64(count))...)
		for _, n := range values {
			expected = append(expected, compositeInt(n)...)
		}
		outputs = append(outputs, fmt.Sprintf("%t:%s", mode == 2, check(arrayBuffer.Bytes(), expected)))
		mapBuffer := buffer()
		// Decode each emitted pair with the ordinary wire readers, and check its
		// original byte segment against the independently encoded pair.
		if hasPtr {
			data := make(map[int64]*int64, len(values))
			for i, n := range values {
				data[int64(i)-1] = new(n)
			}
			enc.encodeMap(mapBuffer, reflect.ValueOf(data), encInt, encInt, 0, 1)
		} else {
			data := make(map[int64]int64, len(values))
			for i, n := range values {
				data[int64(i)-1] = n
			}
			enc.encodeMap(mapBuffer, reflect.ValueOf(data), encInt, encInt, 0, 0)
		}
		wire := mapBuffer.Bytes()[1:]
		dec := new(Decoder)
		dec.buf.SetBytes(wire)
		state := dec.newDecoderState(&dec.buf)
		if got := state.decodeUint(); got != uint64(len(values)) ||
			!bytes.Equal(wire[:dec.buf.offset], compositeUint(got)) {
			t.Fatal("map count differed")
		}
		ordered := make([][]byte, len(values))
		for range values {
			start := dec.buf.offset
			key, value := state.decodeInt(), state.decodeInt()
			if key < -1 || key >= int64(len(values))-1 || ordered[key+1] != nil || value != values[key+1] {
				t.Fatalf("map pair (%d,%d) doesn't match input", key, value)
			}
			want := append(compositeInt(key), compositeInt(value)...)
			check(wire[start:dec.buf.offset], want)
			ordered[key+1] = want
		}
		if dec.buf.Len() != 0 {
			t.Fatal("map trailing bytes")
		}
		dec.freeDecoderState(state)
		normalized := append([]byte{9}, compositeUint(uint64(len(values)))...)
		for _, pair := range ordered {
			normalized = append(normalized, pair...)
		}
		outputs = append(outputs, fmt.Sprintf("%x", normalized))
		reflectBuffer := buffer()
		reflectState := enc.newEncoderState(reflectBuffer)
		reflectState.sendZero = send
		var reflectErr error
		func() {
			defer catchError(&reflectErr)
			encodeReflectValue(reflectState, scalar, encInt, compositeFlag(mode != 0))
		}()
		enc.freeEncoderState(reflectState)
		expected = []byte{9}
		if mode == 2 {
			if reflectErr == nil || reflectErr.Error() != "gob: encodeReflectValue: nil element" {
				t.Fatalf("nil reflective element: %v", reflectErr)
			}
			check(reflectBuffer.Bytes(), expected)
			outputs = append(outputs, "nil")
		} else {
			if reflectErr != nil {
				t.Fatal(reflectErr)
			}
			if a != 0 || send {
				expected = append(expected, compositeInt(a)...)
			}
			outputs = append(outputs, check(reflectBuffer.Bytes(), expected))
		}
		fmt.Fprintf(rows, "%d %d %d %d %d %d", mode, compositeFlag(hasPtr), compositeFlag(send), a, b, c)
		for _, v := range values {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(outputs, "|"))
	}
	for mode := range 3 {
		for _, ptr := range []bool{false, true} {
			for _, send := range []bool{false, true} {
				emit(mode, ptr, send, 0, 0, 0, nil)
				emit(mode, ptr, send, 0, 1, -1, []int64{0, -1, 1})
				emit(mode, ptr, send, math.MinInt64, 0, math.MaxInt64, []int64{math.MinInt64, 0, math.MaxInt64})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		next := func() int64 {
			if rng.IntN(2) == 0 {
				return 0
			}
			return int64(rng.Uint64())
		}
		for i := range 17000 {
			values := make([]int64, rng.IntN(9))
			for j := range values {
				values[j] = next()
			}
			emit(i%3, rng.IntN(2) == 0, rng.IntN(2) == 0, next(), next(), next(), values)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
