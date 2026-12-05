package gob

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGobDecodeArrays(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_ARRAYS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	intType := reflect.TypeFor[int64]()
	opError := errors.New("int64 array element overflow")
	run := func(values []int64, mode int, mismatch bool) {
		t.Helper()
		source := reflect.New(reflect.ArrayOf(len(values), intType)).Elem()
		for i, v := range values {
			source.Index(i).SetInt(v)
		}
		var stream bytes.Buffer
		if err := NewEncoder(&stream).EncodeValue(source); err != nil {
			t.Fatal(err)
		}
		wire := bytes.Clone(stream.Bytes())
		newState := func() (*Decoder, *decoderState) {
			dec := NewDecoder(bytes.NewReader(wire))
			if dec.decodeTypeSequence(false); dec.err != nil {
				t.Fatal(dec.err)
			}
			state := dec.newDecoderState(&dec.buf)
			if delta := state.decodeUint(); delta != 0 {
				t.Fatalf("encoder singleton delta %d", delta)
			}
			return dec, state
		}
		write := func(operation, count int, payload []byte, want string) {
			fmt.Fprintf(rows, "%d %d", operation, count)
			for _, b := range payload {
				fmt.Fprintf(rows, " %d", b)
			}
			fmt.Fprintf(rows, "|%s\n", want)
		}
		format := func(vs []int64, remaining int) string {
			parts := make([]string, len(vs))
			for i, v := range vs {
				parts[i] = strconv.FormatInt(v, 10)
			}
			return fmt.Sprintf("%s:%d", strings.Join(parts, ","), remaining)
		}
		read := func(dest reflect.Value) []int64 {
			result := make([]int64, dest.Len())
			for i := range result {
				slot := dest.Index(i)
				if slot.Kind() == reflect.Pointer {
					if slot.IsNil() {
						t.Fatalf("pointer slot %d still nil", i)
					}
					slot = slot.Elem()
				}
				result[i] = slot.Int()
			}
			return result
		}
		dec, state := newState()
		full := bytes.Clone(dec.buf.Bytes())
		expectedLength := len(values)
		if mismatch {
			expectedLength++
		}
		array := reflect.New(reflect.ArrayOf(expectedLength, intType)).Elem()
		for i := range array.Len() {
			array.Index(i).SetInt(991)
		}
		var fast decHelper
		if mode%2 == 1 {
			fast = decArrayHelper[reflect.Int64]
			if fast == nil {
				t.Fatal("missing int64 array helper")
			}
		}
		var decodeErr error
		func() {
			defer catchError(&decodeErr)
			dec.decodeArray(state, array, decInt64, expectedLength, opError, fast)
		}()
		if mismatch {
			if decodeErr == nil || decodeErr.Error() != "gob: length mismatch in decodeArray" || dec.buf.Len() != len(full)-1 {
				t.Fatalf("length mismatch returned %v with %d bytes left", decodeErr, dec.buf.Len())
			}
			for _, v := range read(array) {
				if v != 991 {
					t.Fatal("length mismatch changed destination")
				}
			}
			write(0, expectedLength, full, fmt.Sprintf("mismatch:%d", len(full)-1))
		} else {
			got := read(array)
			if decodeErr != nil || dec.buf.Len() != 0 || !slices.Equal(got, values) {
				t.Fatalf("array returned %v %v", got, decodeErr)
			}
			write(0, len(values), full, format(values, 0))
		}
		dec.freeDecoderState(state)
		dec, state = newState()
		if got := state.decodeUint(); got != uint64(len(values)) {
			t.Fatalf("wire length %d", got)
		}
		payload := bytes.Clone(dec.buf.Bytes())
		var dest reflect.Value
		fast = nil
		fastCalled, fastHandled := false, false
		switch mode {
		case 0, 1:
			dest = reflect.New(source.Type()).Elem()
			if mode == 1 {
				fast = func(state *decoderState, v reflect.Value, n int, ovfl error) bool {
					fastCalled = true
					fastHandled = decArrayHelper[reflect.Int64](state, v, n, ovfl)
					return fastHandled
				}
			}
		case 2:
			dest = reflect.New(reflect.TypeFor[[]int64]()).Elem()
			dest.Set(reflect.MakeSlice(dest.Type(), len(values)/2, len(values)/2))
		case 3:
			dest = reflect.New(reflect.TypeFor[[]*int64]()).Elem()
			// A handwritten helper declining this receiver sends the call through
			// ordinary slot allocation and element operations.
			dest.Set(reflect.MakeSlice(dest.Type(), len(values), len(values)))
			fast = func(*decoderState, reflect.Value, int, error) bool { fastCalled = true; return false }
		}
		dec.decodeArrayHelper(state, dest, decInt64, len(values), opError, fast)
		if fastCalled != (mode == 1 || mode == 3) || fastHandled != (mode == 1) {
			t.Fatalf("unexpected helper route for mode %d", mode)
		}
		got := read(dest)
		if dec.buf.Len() != 0 || !slices.Equal(got, values) {
			t.Fatalf("helper mode %d returned %v, want %v", mode, got, values)
		}
		write(1, len(values), payload, format(values, 0))
		dec.freeDecoderState(state)
	}
	for mode := range 4 {
		for _, values := range [][]int64{nil, {0}, {-1, 127, 128}, {math.MinInt64, math.MaxInt64}} {
			run(values, mode, false)
			run(values, mode, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			values := make([]int64, rng.IntN(13))
			for j := range values {
				values[j] = int64(rng.Uint64())
			}
			run(values, i%4, i%5 == 0)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
