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

type testBool bool
type testI8 int8
type testI16 int16
type testI32 int32
type testI64 int64
type testU8 uint8
type testU16 uint16
type testU32 uint32
type testU64 uint64

func TestGoLeanGobDecodeScalars(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_SCALARS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	basic := [][]reflect.Type{
		{reflect.TypeFor[bool]()},
		{reflect.TypeFor[int8](), reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64]()},
		{reflect.TypeFor[uint8](), reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64]()},
	}
	named := [][]reflect.Type{
		{reflect.TypeFor[testBool]()},
		{reflect.TypeFor[testI8](), reflect.TypeFor[testI16](), reflect.TypeFor[testI32](), reflect.TypeFor[testI64]()},
		{reflect.TypeFor[testU8](), reflect.TypeFor[testU16](), reflect.TypeFor[testU32](), reflect.TypeFor[testU64]()},
	}
	ops := [][]decOp{{decBool}, {decInt8, decInt16, decInt32, decInt64}, {decUint8, decUint16, decUint32, decUint64}}
	wantOverflow := errors.New("scalar fixture overflow")
	emit := func(kind int, number uint64, useNamed bool) {
		t.Helper()
		var source any = number
		if kind == 0 {
			source = number != 0
		}
		if kind == 1 {
			source = int64(number)
		}
		var stream bytes.Buffer
		if err := NewEncoder(&stream).Encode(source); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&stream)
		if dec.decodeTypeSequence(false); dec.err != nil {
			t.Fatal(dec.err)
		}
		marker := dec.newDecoderState(&dec.buf)
		if marker.decodeUint() != 0 {
			t.Fatal("missing singleton marker")
		}
		payload := bytes.Clone(dec.buf.Bytes())
		dec.freeDecoderState(marker)
		out := make([]string, 0, len(ops[kind]))
		for i, op := range ops[kind] {
			rt := basic[kind][i]
			if useNamed {
				rt = named[kind][i]
			}
			dest := reflect.New(rt).Elem()
			want := source
			tooLarge := false
			if kind == 0 {
				dest.SetBool(number == 0)
			}
			if kind == 1 {
				dest.SetInt(17)
				bits := rt.Bits()
				tooLarge = bits < 64 && (int64(number) < -(int64(1)<<(bits-1)) || int64(number) > (int64(1)<<(bits-1))-1)
				if tooLarge {
					want = int64(17)
				}
			}
			if kind == 2 {
				dest.SetUint(17)
				bits := rt.Bits()
				tooLarge = bits < 64 && number > (uint64(1)<<bits)-1
				if tooLarge {
					want = uint64(17)
				}
			}
			b := decBuffer{data: payload}
			state := dec.newDecoderState(&b)
			var gotErr error
			func() {
				defer catchError(&gotErr)
				op(&decInstr{ovfl: wantOverflow}, state, dest)
			}()
			var got any
			switch kind {
			case 0:
				got = dest.Bool()
			case 1:
				got = dest.Int()
			case 2:
				got = dest.Uint()
			}
			if got != want || tooLarge && gotErr != wantOverflow || !tooLarge && gotErr != nil || b.Len() != 0 {
				t.Fatalf("scalar kind %d into %v from %v: got %v, %v, remaining=%d; want %v overflow=%t", kind, rt, source, got, gotErr, b.Len(), want, tooLarge)
			}
			if kind == 0 {
				if got == true {
					got = 1
				} else {
					got = 0
				}
			}
			out = append(out, fmt.Sprintf("%v:%t:0", got, tooLarge))
			dec.freeDecoderState(state)
		}
		fmt.Fprint(rows, kind)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(out, "|"))
	}
	for _, alias := range []bool{false, true} {
		emit(0, 0, alias)
		emit(0, 1, alias)
		for _, v := range []int64{math.MinInt64, math.MinInt32 - 1, math.MinInt32, math.MinInt16 - 1, math.MinInt16,
			math.MinInt8 - 1, math.MinInt8, -1, 0, 1, math.MaxInt8, math.MaxInt8 + 1, math.MaxInt16, math.MaxInt16 + 1,
			math.MaxInt32, math.MaxInt32 + 1, math.MaxInt64} {
			emit(1, uint64(v), alias)
		}
		for _, v := range []uint64{0, 1, 127, 128, math.MaxUint8, math.MaxUint8 + 1, math.MaxUint16, math.MaxUint16 + 1,
			math.MaxUint32, math.MaxUint32 + 1, math.MaxUint64} {
			emit(2, v, alias)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			trim := 64 - []uint{8, 16, 32, 64}[i%4]
			signed := int64(rng.Uint64()<<trim) >> trim
			unsigned := rng.Uint64() << trim >> trim
			emit(1, uint64(signed), i%8 >= 4)
			emit(2, unsigned, i%8 >= 4)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
