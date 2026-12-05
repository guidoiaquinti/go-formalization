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
	"strings"
	"testing"
)

type dispatchWire struct{ A, Skip, B int64 }
type dispatchTarget struct {
	B     int64
	A     *int64
	Local int64
}
type dispatchWrong struct{ A bool }
type dispatchUnmatched struct{ Unmatched int64 }

func TestGoLeanGobDecodeDispatch(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_DISPATCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	compiledProfiles := 0
	status := func(err error) string {
		t.Helper()
		if err == nil {
			return "ok"
		}
		message := err.Error()
		switch {
		case strings.Contains(message, "no fields matched compiling decoder"):
			return "no-match"
		case strings.Contains(message, "wrong type") && strings.Contains(message, "received field"):
			return "field"
		case strings.Contains(message, "type mismatch in decoder") || strings.Contains(message, "decoding into local type"):
			return "type"
		default:
			t.Fatalf("unexpected Gob error %q", message)
			return ""
		}
	}
	emit := func(isStruct, mode int, scalar int64, source dispatchWire) {
		t.Helper()
		var wire bytes.Buffer
		var input any = scalar
		if isStruct == 1 {
			input = source
		}
		enc := NewEncoder(&wire)
		if err := enc.Encode(input); err != nil {
			t.Fatal(err)
		}
		if err := enc.Encode(int64(-909)); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&wire)
		id := dec.decodeTypeSequence(false)
		if dec.err != nil {
			t.Fatal(dec.err)
		}
		payload := bytes.Clone(dec.buf.Bytes())
		wantCompile := "type"
		wantDecode := fmt.Sprintf("type:%d", len(payload))
		destScalar := int64(-81)
		destStruct := dispatchTarget{B: -81, Local: 19}
		destWrong := dispatchWrong{A: true}
		destUnmatched := dispatchUnmatched{Unmatched: 99}
		var dest reflect.Value
		switch mode {
		case 0:
			dest = reflect.ValueOf(&destScalar).Elem()
			if isStruct == 0 {
				wantCompile = "1:1:1"
				wantDecode = fmt.Sprintf("ok:%d:0", scalar)
			}
		case 1:
			dest = reflect.New(reflect.TypeFor[bool]()).Elem()
			dest.SetBool(true)
		case 2:
			dest = reflect.ValueOf(&destStruct).Elem()
			if isStruct == 1 {
				wantCompile = "2:3:101"
				a, b := "nil", int64(-81)
				if source.A != 0 {
					a = strconv.FormatInt(source.A, 10)
				}
				if source.B != 0 {
					b = source.B
				}
				wantDecode = fmt.Sprintf("ok:%s:%d:0", a, b)
			}
		case 3:
			dest = reflect.ValueOf(&destWrong).Elem()
			if isStruct == 1 {
				wantCompile = "field"
				wantDecode = fmt.Sprintf("field:%d", len(payload))
			}
		case 4:
			dest = reflect.ValueOf(&destUnmatched).Elem()
			if isStruct == 1 {
				wantCompile = "0:3:000"
				wantDecode = fmt.Sprintf("no-match:%d", len(payload))
			}
		case 5:
			dest = reflect.New(reflect.TypeFor[struct{}]()).Elem()
			if isStruct == 1 {
				wantCompile = "0:3:000"
				wantDecode = "ok:0"
			}
		case 6:
			wantCompile = "unused"
			wantDecode = "ok:0"
		}
		compile := "unused"
		if dest.IsValid() {
			compiledProfiles++
			engine, err := dec.compileDec(id, userType(dest.Type()))
			compile = status(err)
			if err == nil {
				if engine == nil {
					t.Fatal("missing compiled engine")
				}
				var fields strings.Builder
				for i, op := range engine.instr {
					if op.op == nil || op.field != i {
						t.Fatalf("invalid instruction %d", i)
					}
					digit := "0"
					if op.index != nil || isStruct == 0 {
						digit = "1"
					}
					fields.WriteString(digit)
				}
				compile = fmt.Sprintf("%d:%d:%s", engine.numInstr, len(engine.instr), fields.String())
			}
		}
		if compile != wantCompile || dec.buf.Len() != len(payload) {
			t.Fatalf("compiler %d/%d: got %q want %q", isStruct, mode, compile, wantCompile)
		}
		dec.decodeValue(id, dest)
		decode := fmt.Sprintf("%s:%d", status(dec.err), dec.buf.Len())
		if dec.err == nil {
			if mode == 0 {
				decode = fmt.Sprintf("ok:%d:%d", destScalar, dec.buf.Len())
			}
			if mode == 2 {
				a := "nil"
				if destStruct.A != nil {
					a = strconv.FormatInt(*destStruct.A, 10)
				}
				decode = fmt.Sprintf("ok:%s:%d:%d", a, destStruct.B, dec.buf.Len())
			}
			var next int64
			if err := dec.Decode(&next); err != nil || next != -909 {
				t.Fatalf("dispatch followup %d, %v", next, err)
			}
		} else {
			if mode == 0 && destScalar != -81 || mode == 1 && !dest.Bool() ||
				mode == 2 && (destStruct.A != nil || destStruct.B != -81) ||
				!destWrong.A || destUnmatched.Unmatched != 99 {
				t.Fatal("failed decode mutated destination")
			}
		}
		if destStruct.Local != 19 || decode != wantDecode {
			t.Fatalf("dispatch %d/%d: got %q want %q", isStruct, mode, decode, wantDecode)
		}
		fmt.Fprintf(rows, "%d %d", isStruct, mode)
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%s|%s\n", compile, decode)
	}
	for mode := range 7 {
		emit(0, mode, math.MinInt64, dispatchWire{})
		emit(1, mode, 0, dispatchWire{})
		emit(1, mode, 0, dispatchWire{math.MaxInt64, 19, -128})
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
			emit(i%2, rng.IntN(7), next(), dispatchWire{next(), next(), next()})
		}
	}
	t.Logf("%d direct compilation profiles", compiledProfiles)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
