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

type operationInt int64
type operationSlice []operationInt
type operationArray [3]operationInt
type operationBytes []byte

func TestGoLeanGobDecodeOperations(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_OPERATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	basic := []reflect.Type{reflect.TypeFor[int64](), reflect.TypeFor[[]int64](), reflect.TypeFor[[3]int64](), reflect.TypeFor[[]byte]()}
	named := []reflect.Type{reflect.TypeFor[operationInt](), reflect.TypeFor[operationSlice](), reflect.TypeFor[operationArray](), reflect.TypeFor[operationBytes]()}
	overflow := errors.New("operation overflow")
	emit := func(kind int, vals []int64, useNamed bool) {
		t.Helper()
		var source any
		switch kind {
		case 0:
			source = vals[0]
		case 1:
			source = vals
		case 2:
			source = [3]int64{vals[0], vals[1], vals[2]}
		case 3:
			data := make([]byte, len(vals))
			for i, v := range vals {
				data[i] = byte(v)
			}
			source = data
		}
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(source); err != nil {
			t.Fatal(err)
		}
		newState := func() (*Decoder, *decoderState, typeId) {
			dec := NewDecoder(bytes.NewReader(wire.Bytes()))
			id := dec.decodeTypeSequence(false)
			if dec.err != nil {
				t.Fatal(dec.err)
			}
			state := dec.newDecoderState(&dec.buf)
			if delta := state.decodeUint(); delta != 0 {
				t.Fatal("missing singleton marker")
			}
			return dec, state, id
		}
		dec, state, id := newState()
		payload := bytes.Clone(state.b.Bytes())
		rt := basic[kind]
		if useNamed {
			rt = named[kind]
		}
		op := dec.decOpFor(id, rt, "operation fixture", make(map[reflect.Type]*decOp))
		if op == nil || *op == nil {
			t.Fatal("missing decode operation")
		}
		cached := map[reflect.Type]*decOp{rt: op}
		if dec.decOpFor(id, rt, "operation fixture", cached) != op {
			t.Fatal("decode operation did not reuse in-progress entry")
		}
		dest := reflect.New(rt).Elem()
		instruction := decInstr{op: *op, ovfl: overflow}
		(*op)(&instruction, state, dest)
		got := make([]int64, 0, len(vals))
		if kind == 0 {
			got = append(got, dest.Int())
		} else {
			for i := range dest.Len() {
				if kind == 3 {
					got = append(got, int64(dest.Index(i).Uint()))
				} else {
					got = append(got, dest.Index(i).Int())
				}
			}
		}
		if !slices.Equal(got, vals) || state.b.Len() != 0 {
			t.Fatalf("store kind %d into %v: got %v want %v", kind, rt, got, vals)
		}
		dec.freeDecoderState(state)
		dec, state, id = newState()
		ignore := dec.decIgnoreOpFor(id, make(map[typeId]*decOp))
		if ignore == nil || *ignore == nil {
			t.Fatal("missing ignore operation")
		}
		if dec.decIgnoreOpFor(id, map[typeId]*decOp{id: ignore}) != ignore {
			t.Fatal("ignore operation did not reuse in-progress entry")
		}
		instruction = decInstr{op: *ignore, ovfl: overflow}
		(*ignore)(&instruction, state, noValue)
		if state.b.Len() != 0 {
			t.Fatalf("ignore kind %d: %d bytes left", kind, state.b.Len())
		}
		dec.freeDecoderState(state)
		parts := make([]string, len(got))
		for i, v := range got {
			parts[i] = strconv.FormatInt(v, 10)
		}
		fmt.Fprint(rows, kind)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s:0|0\n", strings.Join(parts, ","))
	}
	var storeError, ignoreError error
	func() {
		defer catchError(&storeError)
		NewDecoder(bytes.NewReader(nil)).decOpFor(tInt, reflect.TypeFor[chan int](), "unsupported", make(map[reflect.Type]*decOp))
	}()
	func() {
		defer catchError(&ignoreError)
		NewDecoder(bytes.NewReader(nil)).decIgnoreOpFor(typeId(1<<20), make(map[typeId]*decOp))
	}()
	if storeError == nil || !strings.Contains(storeError.Error(), "decode can't handle type chan int") ||
		ignoreError == nil || !strings.Contains(ignoreError.Error(), "undefined type") {
		t.Fatalf("ordinary operation selection errors: %v / %v", storeError, ignoreError)
	}
	fmt.Fprintln(rows, "4|unsupported|undefined")
	for _, named := range []bool{false, true} {
		for _, n := range []int64{0, -1, 127, 128, math.MinInt64, math.MaxInt64} {
			emit(0, []int64{n}, named)
			emit(1, []int64{n, 0, -1}, named)
			emit(2, []int64{n, 0, -1}, named)
			emit(3, []int64{int64(byte(n)), 0, 255}, named)
		}
		emit(1, nil, named)
		emit(3, nil, named)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			kind := i % 4
			n := rng.IntN(13)
			if kind == 0 {
				n = 1
			}
			if kind == 2 {
				n = 3
			}
			vals := make([]int64, n)
			for j := range vals {
				vals[j] = int64(rng.Uint64())
				if kind == 3 {
					vals[j] = int64(byte(vals[j]))
				}
			}
			emit(kind, vals, i%8 < 4)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
