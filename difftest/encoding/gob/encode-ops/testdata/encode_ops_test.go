package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

type emitterBool bool
type emitterInt int64
type emitterUint uint64
type emitterFloat32 float32
type emitterFloat float64
type emitterComplex64 complex64
type emitterComplex complex128
type emitterBytes []byte
type emitterString string

func emitterUintSpec(v uint64) []byte {
	if v < 128 {
		return []byte{byte(v)}
	}
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], v)
	tail := bytes.TrimLeft(word[:], "\x00")
	return append([]byte{byte(-len(tail))}, tail...)
}
func emitterIntSpec(v int64) []byte {
	if v < 0 {
		return emitterUintSpec(uint64(-(v+1))*2 + 1)
	}
	return emitterUintSpec(uint64(v) * 2)
}
func emitterFloatSpec(v float64) []byte {
	var word [8]byte
	binary.LittleEndian.PutUint64(word[:], math.Float64bits(v))
	return emitterUintSpec(binary.BigEndian.Uint64(word[:]))
}
func emitterFlag(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestGoLeanGobEncodeOps(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_ENCODE_OPS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(send, hasInstr, named, narrow bool, start, field int, flag bool, i int64, u uint64, re, im float64, data []byte) {
		t.Helper()
		var instr *encInstr
		if hasInstr {
			instr = &encInstr{field: field}
		}
		values := []any{flag, i, u, re, complex(re, im), data, string(data)}
		if named {
			values = []any{emitterBool(flag), emitterInt(i), emitterUint(u), emitterFloat(re), emitterComplex(complex(re, im)), emitterBytes(data), emitterString(data)}
		}
		if narrow {
			a, b := float32(re), float32(im)
			values[3], values[4] = a, complex(a, b)
			if named {
				values[3], values[4] = emitterFloat32(a), emitterComplex64(complex(a, b))
			}
			re, im = float64(a), float64(b)
		}
		octets := append(emitterUintSpec(uint64(len(data))), data...)
		encoded := [][]byte{{byte(emitterFlag(flag))}, emitterIntSpec(i), emitterUintSpec(u), emitterFloatSpec(re),
			append(emitterFloatSpec(re), emitterFloatSpec(im)...), octets, octets, {0}}
		nonzero := []bool{flag, i != 0, u != 0, re != 0, re != 0 || im != 0, len(data) != 0, len(data) != 0, true}
		ops := []encOp{encBool, encInt, encUint, encFloat, encComplex, encUint8Array, encString, encStructTerminator}
		outputs := make([]string, len(ops))
		for j, op := range ops {
			var buffer encBuffer
			buffer.Write([]byte{9})
			state := encoderState{b: &buffer, fieldnum: start, sendZero: send}
			target := reflect.Value{}
			if j < len(values) {
				target = reflect.ValueOf(values[j])
			}
			op(instr, &state, target)
			want := []byte{9}
			wantField := start
			if nonzero[j] || send {
				if hasInstr && j != 7 {
					want = append(want, emitterUintSpec(uint64(field-start))...)
					wantField = field
				}
				want = append(want, encoded[j]...)
			}
			if !bytes.Equal(buffer.Bytes(), want) || state.fieldnum != wantField || state.sendZero != send {
				t.Fatalf("encoder operation %d named=%t sendZero=%t: got %d:%x want %d:%x", j, named, send, state.fieldnum, buffer.Bytes(), wantField, want)
			}
			outputs[j] = fmt.Sprintf("%d:%x", state.fieldnum, buffer.Bytes())
		}
		fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d", emitterFlag(send), start, emitterFlag(hasInstr), field, emitterFlag(flag), i, u, math.Float64bits(re), math.Float64bits(im))
		for _, v := range data {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(outputs, "|"))
	}
	edge := []float64{0, math.Copysign(0, -1), -1, math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat32,
		math.MaxFloat32, math.MaxFloat64, math.Inf(1), math.Inf(-1), math.Float64frombits(0x7ff8000000000032)}
	for _, send := range []bool{false, true} {
		for _, hasInstr := range []bool{false, true} {
			for _, named := range []bool{false, true} {
				for j, v := range edge {
					emit(send, hasInstr, named, false, -1, 127, j%2 == 1, int64(j-5), uint64(j), v, 0, nil)
					emit(send, hasInstr, named, true, 0, 128, j%2 == 0, -int64(j), uint64(j), 0, v, []byte{0, 127, 255})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		nextFloat := func() float64 {
			u := rng.Uint64()
			if u&0x7ff0000000000000 == 0x7ff0000000000000 {
				u ^= 0x0010000000000000
			}
			return math.Float64frombits(u)
		}
		for j := range 17000 {
			i, u := int64(rng.Uint64()), rng.Uint64()
			a, b := nextFloat(), nextFloat()
			data := make([]byte, rng.IntN(21))
			for k := range data {
				data[k] = byte(rng.Uint32())
			}
			if j%5 == 0 {
				i, u, a, b, data = 0, 0, 0, 0, nil
			}
			start := rng.IntN(8) - 1
			emit(j%2 == 0, rng.IntN(2) == 0, j%4 < 2, j%3 == 0, start, start+rng.IntN(300), rng.IntN(2) == 0, i, u, a, b, data)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
