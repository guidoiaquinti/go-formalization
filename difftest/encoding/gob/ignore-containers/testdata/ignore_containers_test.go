package gob

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type ignoreCallback []byte

func (b ignoreCallback) GobEncode() ([]byte, error) { return []byte(b), nil }

func TestGoLeanGobIgnoreContainers(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_IGNORE_CONTAINERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	setup := func(source any) []byte {
		t.Helper()
		var wire bytes.Buffer
		enc := NewEncoder(&wire)
		if err := enc.Encode(source); err != nil {
			t.Fatal(err)
		}
		if err := enc.Encode(int64(-909)); err != nil {
			t.Fatal(err)
		}
		return wire.Bytes()
	}
	emit := func(wire []byte, operation, length, mode int) {
		t.Helper()
		dec := NewDecoder(bytes.NewReader(wire))
		if dec.decodeTypeSequence(false); dec.err != nil {
			t.Fatal(dec.err)
		}
		state := dec.newDecoderState(&dec.buf)
		defer dec.freeDecoderState(state)
		if delta := state.decodeUint(); delta != 0 {
			t.Fatal("missing singleton delta")
		}
		if operation == 0 {
			if got := state.decodeUint(); got != uint64(length) {
				t.Fatalf("helper source length %d", got)
			}
		}
		payload := bytes.Clone(state.b.Bytes())
		expected := length
		if mode != 0 {
			expected++
		}
		wantStatus, wantLeft, wantCalls := "ok", 0, length
		switch operation {
		case 0:
			if mode != 0 {
				wantStatus = "short-container"
			}
		case 1:
			if mode != 0 {
				wantStatus, wantLeft, wantCalls = "mismatch", len(payload)-1, 0
			}
		case 2:
			wantCalls = length * 2
		case 4:
			wantCalls = 0
		}
		calls := 0
		var mapOrder []byte
		element := func(instr *decInstr, s *decoderState, v reflect.Value) {
			if s != state || v.IsValid() {
				t.Fatal("discard element got a destination or wrong state")
			}
			calls++
			ignoreUint(instr, s, v)
		}
		key := func(instr *decInstr, s *decoderState, v reflect.Value) {
			mapOrder = append(mapOrder, 'k')
			element(instr, s, v)
		}
		mapped := func(instr *decInstr, s *decoderState, v reflect.Value) {
			mapOrder = append(mapOrder, 'v')
			element(instr, s, v)
		}
		var decodeErr error
		func() {
			defer catchError(&decodeErr)
			switch operation {
			case 0:
				dec.ignoreArrayHelper(state, element, expected)
			case 1:
				dec.ignoreArray(state, element, expected)
			case 2:
				dec.ignoreMap(state, key, mapped)
			case 3:
				dec.ignoreSlice(state, element)
			case 4:
				dec.ignoreGobDecoder(state)
			}
		}()
		gotStatus := "ok"
		if decodeErr != nil {
			switch {
			case strings.Contains(decodeErr.Error(), "length mismatch in ignoreArray"):
				gotStatus = "mismatch"
			case strings.Contains(decodeErr.Error(), "length exceeds input size"):
				gotStatus = "short-container"
			default:
				t.Fatalf("unexpected discard error %v", decodeErr)
			}
		}
		if operation == 2 && string(mapOrder) != strings.Repeat("kv", length) {
			t.Fatal("map discard lost key/value operation ordering")
		}
		if gotStatus != wantStatus || state.b.Len() != wantLeft || calls != wantCalls {
			t.Fatalf("discard op %d length %d: status %s remaining %d calls %d; want %s %d %d", operation, length, gotStatus, state.b.Len(), calls, wantStatus, wantLeft, wantCalls)
		}
		var next int64
		if err := dec.Decode(&next); err != nil || next != -909 {
			t.Fatalf("post-discard next %d %v", next, err)
		}
		fmt.Fprintf(rows, "%d %d", operation, expected)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s:%d\n", gotStatus, wantLeft)
	}
	emitAll := func(values []int64, mode int) {
		t.Helper()
		itemType := reflect.TypeFor[int64]()
		arr := reflect.New(reflect.ArrayOf(len(values), itemType)).Elem()
		m := make(map[int64]int64, len(values))
		octets := make(ignoreCallback, len(values))
		for i, v := range values {
			arr.Index(i).SetInt(v)
			m[int64(i)-3] = v
			octets[i] = byte(v)
		}
		wire := setup(arr.Interface())
		emit(wire, 0, len(values), mode)
		emit(wire, 1, len(values), mode)
		emit(setup(m), 2, len(values), 0)
		emit(setup(values), 3, len(values), 0)
		emit(setup(octets), 4, len(values), 0)
	}
	for mode := range 2 {
		for _, values := range [][]int64{nil, {0}, {-1, 128, 255}, {math.MinInt64, math.MaxInt64}} {
			emitAll(values, mode)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			values := make([]int64, rng.IntN(13))
			for j := range values {
				values[j] = int64(rng.Uint64())
			}
			mode := 0
			if i%7 == 0 {
				mode = 1
			}
			emitAll(values, mode)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
