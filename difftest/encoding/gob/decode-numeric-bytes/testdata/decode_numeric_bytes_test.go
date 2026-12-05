package gob

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

type numericFloat32 float32
type numericFloat64 float64
type numericComplex64 complex64
type numericComplex128 complex128
type numericBytes []byte
type numericString string

func TestGoLeanGobDecodeNumericBytes(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_NUMERIC_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	payloadFor := func(source any) []byte {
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
		defer dec.freeDecoderState(state)
		if delta := state.decodeUint(); delta != 0 {
			t.Fatal("missing singleton marker")
		}
		return bytes.Clone(state.b.Bytes())
	}
	write := func(kind, cap int, payload []byte, want string) {
		fmt.Fprintf(rows, "%d %d", kind, cap)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s\n", want)
	}
	overflow := errors.New("numeric fixture overflow")
	invoke := func(op decOp, payload []byte, target reflect.Value) (remaining int, err error) {
		dec := new(Decoder)
		dec.buf.SetBytes(payload)
		state := dec.newDecoderState(&dec.buf)
		defer dec.freeDecoderState(state)
		func() {
			defer catchError(&err)
			op(&decInstr{ovfl: overflow}, state, target)
		}()
		return state.b.Len(), err
	}
	tooLarge := func(v float64) bool { return !math.IsInf(v, 0) && math.Abs(v) > math.MaxFloat32 }
	rawLength := func(v float64) int {
		u := bits.ReverseBytes64(math.Float64bits(v))
		if u < 128 {
			return 1
		}
		return 1 + (bits.Len64(u)+7)/8
	}
	emitNumeric := func(kind int, re, im float64, named bool) {
		t.Helper()
		var payload []byte
		var small, large reflect.Value
		var narrow, wide decOp
		var expectedSmall, expectedLarge string
		fails := tooLarge(re)
		remaining := 0
		if kind == 0 {
			payload = payloadFor(re)
			narrow, wide = decFloat32, decFloat64
			sm, lg := reflect.TypeFor[float32](), reflect.TypeFor[float64]()
			if named {
				sm, lg = reflect.TypeFor[numericFloat32](), reflect.TypeFor[numericFloat64]()
			}
			small, large = reflect.New(sm).Elem(), reflect.New(lg).Elem()
			small.SetFloat(1)
			value := float32(re)
			if fails {
				value = 1
			}
			expectedSmall = fmt.Sprint(math.Float32bits(value))
			expectedLarge = fmt.Sprint(math.Float64bits(re))
		} else {
			payload = payloadFor(complex(re, im))
			narrow, wide = decComplex64, decComplex128
			sm, lg := reflect.TypeFor[complex64](), reflect.TypeFor[complex128]()
			if named {
				sm, lg = reflect.TypeFor[numericComplex64](), reflect.TypeFor[numericComplex128]()
			}
			small, large = reflect.New(sm).Elem(), reflect.New(lg).Elem()
			small.SetComplex(1 + 2i)
			if fails {
				remaining = rawLength(im)
			}
			fails = fails || tooLarge(im)
			a, b := float32(re), float32(im)
			if fails {
				a, b = 1, 2
			}
			expectedSmall = fmt.Sprintf("%d,%d", math.Float32bits(a), math.Float32bits(b))
			expectedLarge = fmt.Sprintf("%d,%d", math.Float64bits(re), math.Float64bits(im))
		}
		left, err := invoke(narrow, payload, small)
		if left != remaining || fails && err != overflow || !fails && err != nil {
			t.Fatalf("narrow decoder %v/%v: err=%v remaining=%d; want overflow=%t remaining=%d", re, im, err, left, fails, remaining)
		}
		if leftWide, err := invoke(wide, payload, large); leftWide != 0 || err != nil {
			t.Fatalf("wide result %v remaining %d", err, leftWide)
		}
		var gotSmall, gotLarge string
		if kind == 0 {
			gotSmall = fmt.Sprint(math.Float32bits(float32(small.Float())))
			gotLarge = fmt.Sprint(math.Float64bits(large.Float()))
		} else {
			s, l := small.Complex(), large.Complex()
			gotSmall = fmt.Sprintf("%d,%d", math.Float32bits(float32(real(s))), math.Float32bits(float32(imag(s))))
			gotLarge = fmt.Sprintf("%d,%d", math.Float64bits(real(l)), math.Float64bits(imag(l)))
		}
		if gotSmall != expectedSmall || gotLarge != expectedLarge {
			t.Fatalf("numeric result %v/%v: got %s/%s want %s/%s", re, im, gotSmall, gotLarge, expectedSmall, expectedLarge)
		}
		write(kind, 0, payload, fmt.Sprintf("%s:%t:%d|%s:false:0", gotSmall, fails, left, gotLarge))
	}
	emitBytes := func(data []byte, mode int) {
		t.Helper()
		bytePayload := payloadFor(data)
		stringPayload := payloadFor(string(data))
		if !bytes.Equal(bytePayload, stringPayload) {
			t.Fatal("wire representations differ")
		}
		bytesType, stringType := reflect.TypeFor[[]byte](), reflect.TypeFor[string]()
		if mode%2 == 1 {
			bytesType, stringType = reflect.TypeFor[numericBytes](), reflect.TypeFor[numericString]()
		}
		bs, text := reflect.New(bytesType).Elem(), reflect.New(stringType).Elem()
		var old []byte
		if mode >= 2 {
			bs.Set(reflect.MakeSlice(bytesType, len(data)+2, len(data)+2))
			old = bs.Bytes()
			for i := range old {
				old[i] = 77
			}
		}
		capBefore := bs.Cap()
		text.SetString("prior")
		if left, err := invoke(decUint8Slice, bytePayload, bs); left != 0 || err != nil {
			t.Fatalf("byte slice error %v remaining %d", err, left)
		}
		if left, err := invoke(decString, stringPayload, text); left != 0 || err != nil {
			t.Fatalf("string error %v remaining %d", err, left)
		}
		if !bytes.Equal(bs.Bytes(), data) || bs.Cap() != max(capBefore, len(data)) || text.String() != string(data) {
			t.Fatal("unexpected decoded bytes")
		}
		if len(old) > 0 && (len(data) > 0 && &old[0] != &bs.Bytes()[0] || old[len(data)] != 77 || old[len(data)+1] != 77) {
			t.Fatal("decoder did not reuse original backing slice or changed its tail")
		}
		if len(data) > 0 {
			bytePayload[1] ^= 255
			stringPayload[1] ^= 255
			if bs.Bytes()[0] != data[0] || text.String() != string(data) {
				t.Fatal("destination aliases decoder payload")
			}
			bytePayload[1] ^= 255
		}
		write(2, capBefore, bytePayload, fmt.Sprintf("%x:0|%x:%d:0", text.String(), bs.Bytes(), bs.Cap()))
	}
	edges := []float64{0, math.Copysign(0, -1), 1, -1, math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat32,
		math.MaxFloat32, math.Nextafter(math.MaxFloat32, math.Inf(1)), math.MaxFloat64, math.Inf(1), math.Inf(-1)}
	for _, named := range []bool{false, true} {
		for i, v := range edges {
			emitNumeric(0, v, 0, named)
			emitNumeric(1, v, 1, named)
			emitNumeric(1, 1, v, named)
			if i == 0 {
				emitNumeric(1, v, v, named)
			}
		}
	}
	for mode := range 4 {
		for _, data := range [][]byte{nil, {0}, {0, 127, 128, 255}, []byte("é"), []byte{0xff, 0x80}} {
			emitBytes(data, mode)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		next := func(narrow bool) float64 {
			if narrow {
				bits := rng.Uint32()
				if bits&0x7f800000 == 0x7f800000 {
					bits ^= 0x00800000
				}
				return float64(math.Float32frombits(bits))
			}
			bits := rng.Uint64()
			if bits&0x7ff0000000000000 == 0x7ff0000000000000 {
				bits ^= 0x0010000000000000
			}
			return math.Float64frombits(bits)
		}
		for i := range 17000 {
			a, b := next(i%2 == 0), next(i%4 < 2)
			emitNumeric(0, a, 0, i%3 == 0)
			emitNumeric(1, a, b, i%3 == 0)
			data := make([]byte, rng.IntN(33))
			for j := range data {
				data[j] = byte(rng.Uint32())
			}
			emitBytes(data, i%4)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
