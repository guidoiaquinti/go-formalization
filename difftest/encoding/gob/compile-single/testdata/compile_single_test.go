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

type compilerSigned int64
type compilerUnsigned uint64
type compilerBool bool

func TestGoLeanGobCompileSingle(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_COMPILE_SINGLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	localTypes := []reflect.Type{reflect.TypeFor[int64](), reflect.TypeFor[uint64](), reflect.TypeFor[bool](), reflect.TypeFor[any](), reflect.TypeFor[string]()}
	aliases := []reflect.Type{reflect.TypeFor[compilerSigned](), reflect.TypeFor[compilerUnsigned](), reflect.TypeFor[compilerBool]()}
	remoteNames := []string{"int", "uint", "bool"}
	remoteIDs := []typeId{tInt, tUint, tBool}
	emit := func(wire, target int, number uint64, named bool) {
		t.Helper()
		var value any
		var wantValue string
		switch wire {
		case 0:
			value = int64(number)
			wantValue = strconv.FormatInt(int64(number), 10)
		case 1:
			value = number
			wantValue = strconv.FormatUint(number, 10)
		case 2:
			value = number%2 == 1
			wantValue = strconv.FormatUint(number%2, 10)
		}
		var stream bytes.Buffer
		enc := NewEncoder(&stream)
		if err := enc.Encode(value); err != nil {
			t.Fatal(err)
		}
		if err := enc.Encode(int64(-909)); err != nil {
			t.Fatal(err)
		}
		setup := func() (*Decoder, []byte) {
			dec := NewDecoder(bytes.NewReader(stream.Bytes()))
			id := dec.decodeTypeSequence(false)
			if id != remoteIDs[wire] || dec.err != nil {
				t.Fatalf("singleton header: %v", dec.err)
			}
			return dec, bytes.Clone(dec.buf.Bytes())
		}
		write := func(op int, payload []byte, want string) {
			fmt.Fprintf(rows, "%d %d %d", op, wire, target)
			for _, b := range payload {
				fmt.Fprintf(rows, " %d", b)
			}
			fmt.Fprintf(rows, "|%s\n", want)
		}
		checkEngine := func(engine *decEngine, description string) *decInstr {
			t.Helper()
			if engine == nil || engine.numInstr != 1 || len(engine.instr) != 1 {
				t.Fatal("expected one instruction")
			}
			ins := &engine.instr[0]
			if ins.field != 0 || ins.index != nil || ins.op == nil || ins.ovfl == nil ||
				ins.ovfl.Error() != fmt.Sprintf("value for %q out of range", description) {
				t.Fatalf("bad singleton instruction for %q", description)
			}
			return ins
		}
		dec, payload := setup()
		rt := localTypes[target]
		if named && target < len(aliases) {
			rt = aliases[target]
		}
		engine, err := dec.compileSingle(remoteIDs[wire], userType(rt))
		if wire != target {
			kind := "mismatch"
			message := fmt.Sprintf("gob: decoding into local type %s, received remote type %s", rt, remoteNames[wire])
			if target == 3 {
				kind = "interface"
				message = fmt.Sprintf("gob: local interface type %s can only be decoded from remote interface type; received concrete type %s", rt, remoteNames[wire])
			}
			if engine != nil || err == nil || err.Error() != message || dec.buf.Len() != len(payload) {
				t.Fatalf("compilation mismatch: %v", err)
			}
			write(0, payload, kind)
		} else {
			if err != nil {
				t.Fatal(err)
			}
			ins := checkEngine(engine, rt.String())
			dest := reflect.New(rt).Elem()
			dec.decodeSingle(engine, dest)
			var got string
			switch wire {
			case 0:
				got = strconv.FormatInt(dest.Int(), 10)
			case 1:
				got = strconv.FormatUint(dest.Uint(), 10)
			case 2:
				got = "0"
				if dest.Bool() {
					got = "1"
				}
			}
			if got != wantValue || dec.buf.Len() != 0 {
				t.Fatalf("compiled operation returned %s want %s", got, wantValue)
			}
			write(0, payload, fmt.Sprintf("%d:%d:%s:%d", engine.numInstr, ins.field, got, dec.buf.Len()))
		}
		dec, payload = setup()
		ignored := dec.compileIgnoreSingle(remoteIDs[wire])
		ins := checkEngine(ignored, remoteNames[wire])
		dec.ignoreSingle(ignored)
		if dec.buf.Len() != 0 || dec.err != nil {
			t.Fatal("ignored operation failed to consume payload")
		}
		var next int64
		if err := dec.Decode(&next); err != nil || next != -909 {
			t.Fatalf("post-ignore followup %d, %v", next, err)
		}
		write(1, payload, fmt.Sprintf("%d:%d:discard:0", ignored.numInstr, ins.field))
	}
	for wire := range 3 {
		for target := range 5 {
			for _, n := range []uint64{0, 1, 63, 64, 127, 128, 255, 1 << 63, math.MaxUint64} {
				emit(wire, target, n, true)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			wire := rng.IntN(3)
			target := wire
			if i%4 == 0 {
				target = rng.IntN(5)
			}
			emit(wire, target, rng.Uint64(), i%2 == 0)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
