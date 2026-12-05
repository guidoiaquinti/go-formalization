package gob

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"testing"
)

type helperStructWire struct{ A, Skip, B int64 }
type helperStructTarget struct {
	B     int64
	A     *int64
	Local int64
}

func TestGoLeanGobDecodeStructValues(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_STRUCT_VALUES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	stateFor := func(source any, followup bool) (*Decoder, typeId, []byte) {
		t.Helper()
		var wire bytes.Buffer
		enc := NewEncoder(&wire)
		if err := enc.Encode(source); err != nil {
			t.Fatal(err)
		}
		if followup {
			if err := enc.Encode(int64(-909)); err != nil {
				t.Fatal(err)
			}
		}
		dec := NewDecoder(&wire)
		id := dec.decodeTypeSequence(false)
		if dec.err != nil {
			t.Fatal(dec.err)
		}
		return dec, id, bytes.Clone(dec.buf.Bytes())
	}
	write := func(op, flag int, payload []byte, want string) {
		fmt.Fprintf(rows, "%d %d", op, flag)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s\n", want)
	}
	emitStruct := func(source helperStructWire, preset bool) {
		t.Helper()
		dec, id, payload := stateFor(source, false)
		dest := helperStructTarget{B: -81, Local: 19}
		wantB := dest.B
		if source.B != 0 {
			wantB = source.B
		}
		wantA := "nil"
		if preset {
			dest.A = new(int64(91))
			wantA = "91"
		}
		if source.A != 0 {
			wantA = strconv.FormatInt(source.A, 10)
		}
		original := dest.A
		rv := reflect.ValueOf(&dest).Elem()
		engine, err := dec.compileDec(id, userType(rv.Type()))
		if err != nil {
			t.Fatal(err)
		}
		dec.decodeStruct(engine, rv)
		gotA := "nil"
		if dest.A != nil {
			gotA = strconv.FormatInt(*dest.A, 10)
		}
		if gotA != wantA || dest.B != wantB || dest.Local != 19 || dec.buf.Len() != 0 || preset && dest.A != original {
			t.Fatalf("struct %v into preset=%t: got A=%s B=%d Local=%d left=%d", source, preset, gotA, dest.B, dest.Local, dec.buf.Len())
		}
		code := 0
		if preset {
			code = 1
		}
		write(0, code, payload, fmt.Sprintf("%s:%d:0", wantA, wantB))
	}
	emitIgnore := func(source any, isStruct bool) {
		t.Helper()
		dec, id, payload := stateFor(source, true)
		dec.decodeIgnoredValue(id)
		if dec.err != nil || dec.buf.Len() != 0 {
			t.Fatalf("discard returned %v with %d bytes left", dec.err, dec.buf.Len())
		}
		var followup int64
		if err := dec.Decode(&followup); err != nil || followup != -909 {
			t.Fatalf("discard followup %d: %v", followup, err)
		}
		code := 0
		if isStruct {
			code = 1
		}
		write(1, code, payload, "0")
	}
	for _, value := range []helperStructWire{{}, {1, 0, 0}, {0, 2, 0}, {0, 0, 3}, {math.MinInt64, 1, math.MaxInt64}, {-128, 0, 128}} {
		emitStruct(value, false)
		emitStruct(value, true)
		emitIgnore(value, true)
	}
	for _, value := range []int64{0, -1, 127, 128, math.MinInt64, math.MaxInt64} {
		emitIgnore(value, false)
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
			s := helperStructWire{next(), next(), next()}
			emitStruct(s, i%2 == 0)
			if i%2 == 0 {
				emitIgnore(s, true)
			} else {
				emitIgnore(next(), false)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
