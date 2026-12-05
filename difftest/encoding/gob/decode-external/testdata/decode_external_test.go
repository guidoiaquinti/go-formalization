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
	"strings"
	"testing"
)

type callbackObservation struct {
	data   []byte
	called int
	kind   int
}
type gobCallback callbackObservation
type binaryCallback callbackObservation

var callbackRejected = errors.New("fixture callback rejected ordinary payload")

func observeCallback(observed *callbackObservation, input []byte, kind int) error {
	observed.data = bytes.Clone(input)
	observed.called++
	observed.kind = kind
	if len(input) > 0 && input[0] == 1 {
		return callbackRejected
	}
	return nil
}
func (g gobCallback) GobEncode() ([]byte, error) { return g.data, nil }
func (g *gobCallback) GobDecode(input []byte) error {
	return observeCallback((*callbackObservation)(g), input, 0)
}
func (b binaryCallback) MarshalBinary() ([]byte, error) { return b.data, nil }
func (b *binaryCallback) UnmarshalBinary(input []byte) error {
	return observeCallback((*callbackObservation)(b), input, 1)
}

type externalNamed int64

func (externalNamed) gobExternalMarker() {}

type externalMarker interface{ gobExternalMarker() }

func TestGoLeanGobDecodeExternal(t *testing.T) {
	const name = "golean/gob/external-named"
	RegisterName(name, externalNamed(0))
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_EXTERNAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	stateFor := func(source any) (*Decoder, *decoderState, []byte) {
		t.Helper()
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(source); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&wire)
		if dec.decodeTypeSequence(false); dec.err != nil {
			t.Fatal(dec.err)
		}
		state := dec.newDecoderState(&dec.buf)
		if delta := state.decodeUint(); delta != 0 {
			t.Fatalf("encoder singleton delta %d", delta)
		}
		return dec, state, bytes.Clone(dec.buf.Bytes())
	}
	write := func(prefix string, payload []byte, want string) {
		fmt.Fprint(rows, prefix)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s\n", want)
	}
	emitCallback := func(data []byte, kind int) {
		t.Helper()
		var input any
		var target reflect.Value
		var got *callbackObservation
		if kind == 0 {
			input = gobCallback{data: data}
			receiver := new(gobCallback)
			target = reflect.ValueOf(receiver)
			got = (*callbackObservation)(receiver)
		} else {
			input = binaryCallback{data: data}
			receiver := new(binaryCallback)
			target = reflect.ValueOf(receiver)
			got = (*callbackObservation)(receiver)
		}
		dec, state, payload := stateFor(input)
		defer dec.freeDecoderState(state)
		var decodeErr error
		func() {
			defer catchError(&decodeErr)
			dec.decodeGobDecoder(userType(target.Type()), state, target)
		}()
		code := "ok"
		wantErr := error(nil)
		if len(data) > 0 && data[0] == 1 {
			code = "reject"
			wantErr = callbackRejected
		}
		if decodeErr != wantErr || got.called != 1 || got.kind != kind || !bytes.Equal(got.data, data) || state.b.Len() != 0 {
			t.Fatalf("external callback %d: error %v and observation %+v", kind, decodeErr, got)
		}
		write(fmt.Sprintf("0 %d", kind), payload, fmt.Sprintf("%d:%s:%x:0", kind, code, got.data))
	}
	emitInterface := func(kind, mode int, number int64) {
		t.Helper()
		var source any
		switch kind {
		case 1:
			source = number
		case 2:
			source = externalNamed(number)
		}
		dec, state, payload := stateFor(&source)
		defer dec.freeDecoderState(state)
		var empty any = externalNamed(-17)
		var marker externalMarker = externalNamed(-17)
		dest := reflect.ValueOf(&empty).Elem()
		if mode == 1 {
			dest = reflect.ValueOf(&marker).Elem()
		}
		if kind == 2 && mode == 2 {
			nameToConcreteType.Delete(name)
			defer nameToConcreteType.Store(name, reflect.TypeFor[externalNamed]())
		}
		var decodeErr error
		func() {
			defer catchError(&decodeErr)
			dec.decodeInterface(dest.Type(), state, dest)
		}()
		var want string
		switch {
		case kind == 0:
			want = "nil:0"
		case kind == 2 && mode == 2:
			want = fmt.Sprintf("unregistered:%d", len(payload)-1-len(name))
			if decodeErr == nil || !strings.Contains(decodeErr.Error(), "name not registered for interface") || empty != externalNamed(-17) {
				t.Fatalf("unregistered result %v, %v", empty, decodeErr)
			}
		case kind == 1 && mode == 1:
			want = "unassignable:0"
			if decodeErr == nil || !strings.Contains(decodeErr.Error(), "is not assignable to type") || marker != externalNamed(-17) {
				t.Fatalf("unassignable result %v, %v", marker, decodeErr)
			}
		case kind == 1:
			want = fmt.Sprintf("int64:%d:0", number)
		default:
			want = fmt.Sprintf("named:%d:0", number)
		}
		if decodeErr == nil {
			var got string
			switch v := dest.Interface().(type) {
			case nil:
				got = "nil:0"
			case int64:
				got = fmt.Sprintf("int64:%d:0", v)
			case externalNamed:
				got = fmt.Sprintf("named:%d:0", v)
			}
			if got != want || state.b.Len() != 0 {
				t.Fatalf("interface decoded %q, want %q; remaining %d", got, want, state.b.Len())
			}
		} else {
			got := "unassignable"
			if kind == 2 && mode == 2 {
				got = "unregistered"
			}
			if fmt.Sprintf("%s:%d", got, state.b.Len()) != want {
				t.Fatalf("interface error consumed unexpected bytes: %v", decodeErr)
			}
		}
		registered := 1
		if mode == 2 {
			registered = 0
		}
		namedOnly := 0
		if mode == 1 {
			namedOnly = 1
		}
		write(fmt.Sprintf("1 %d %d", registered, namedOnly), payload, want)
	}
	for kind := range 2 {
		for _, data := range [][]byte{nil, {0}, {1}, {1, 0, 255}, {255, 128, 0}} {
			emitCallback(data, kind)
		}
	}
	for kind := range 3 {
		for mode := range 3 {
			for _, n := range []int64{0, -1, math.MinInt64, math.MaxInt64} {
				emitInterface(kind, mode, n)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			data := make([]byte, rng.IntN(21))
			for j := range data {
				data[j] = byte(rng.Uint32())
			}
			if len(data) > 0 && i%5 == 0 {
				data[0] = 1
			}
			emitCallback(data, i%2)
			emitInterface(rng.IntN(3), rng.IntN(3), int64(rng.Uint64()))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
